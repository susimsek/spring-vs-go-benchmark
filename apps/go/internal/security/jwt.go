package security

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	RoleUser  = "ROLE_USER"
	RoleAdmin = "ROLE_ADMIN"
)

type Claims struct {
	Authorities []string `json:"authorities"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret     []byte
	issuer     string
	ttl        time.Duration
	refreshTTL time.Duration
}

func NewManager(secret, issuer string, ttlSeconds int32, refreshTTLSeconds int32) (*Manager, error) {
	if strings.TrimSpace(secret) == "" || len(secret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be non-blank and contain at least 32 bytes")
	}
	if strings.TrimSpace(issuer) == "" {
		return nil, fmt.Errorf("JWT_ISSUER must not be blank")
	}
	if ttlSeconds < 1 {
		return nil, fmt.Errorf("JWT_TTL_SECONDS must be positive")
	}
	if refreshTTLSeconds < 1 {
		return nil, fmt.Errorf("REFRESH_TOKEN_TTL_SECONDS must be positive")
	}
	return &Manager{secret: []byte(secret), issuer: issuer, ttl: time.Duration(ttlSeconds) * time.Second, refreshTTL: time.Duration(refreshTTLSeconds) * time.Second}, nil
}

func (m *Manager) SigningKey() []byte {
	return append([]byte(nil), m.secret...)
}

func (m *Manager) Issuer() string {
	return m.issuer
}

func (m *Manager) RefreshTTLSeconds() int64 { return int64(m.refreshTTL / time.Second) }

func (m *Manager) TTLSeconds() int64 {
	return int64(m.ttl / time.Second)
}

func (m *Manager) Issue(userID uuid.UUID, now time.Time, authorities ...string) (string, error) {
	roles := append([]string{}, authorities...)
	slices.Sort(roles)
	claims := Claims{Authorities: roles,
		Issuer:    m.issuer,
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl))}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}
