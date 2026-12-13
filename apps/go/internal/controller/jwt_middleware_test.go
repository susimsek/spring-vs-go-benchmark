package controller

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

const testIssuer = "test-issuer"

func TestJWTMiddlewareValidatesIssuedTokens(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	manager, err := security.NewManager(secret, testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, manager), manager).Handler()
	now := time.Now()
	issued, err := manager.Issue(testUserID, now)
	if err != nil {
		t.Fatal(err)
	}
	claims := jwt.RegisteredClaims{
		Issuer: testIssuer, Subject: testUserID.String(),
		IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}
	sign := func(c jwt.RegisteredClaims, key string) string {
		t.Helper()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(key))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	expired := claims
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-90 * time.Second))
	recentlyExpired := claims
	recentlyExpired.ExpiresAt = jwt.NewNumericDate(now.Add(-30 * time.Second))
	missingIssuedAt := claims
	missingIssuedAt.IssuedAt = nil
	missingExpiration := claims
	missingExpiration.ExpiresAt = nil
	wrongIssuer := claims
	wrongIssuer.Issuer = "other"
	futureIssuedAt := claims
	futureIssuedAt.IssuedAt = jwt.NewNumericDate(now.Add(10 * time.Second))
	futureNotBefore := claims
	futureNotBefore.NotBefore = jwt.NewNumericDate(now.Add(90 * time.Second))
	nearNotBefore := claims
	nearNotBefore.NotBefore = jwt.NewNumericDate(now.Add(30 * time.Second))
	invalidWindow := claims
	invalidWindow.IssuedAt = jwt.NewNumericDate(now.Add(-time.Second))
	invalidWindow.ExpiresAt = jwt.NewNumericDate(now.Add(-90 * time.Second))
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"issued token", issued, http.StatusUnprocessableEntity},
		{"wrong signature", sign(claims, "wrong-key-0123456789abcdef012345"), http.StatusUnauthorized},
		{"expired", sign(expired, secret), http.StatusUnauthorized},
		{"recently expired within leeway", sign(recentlyExpired, secret), http.StatusUnprocessableEntity},
		{"missing issued-at", sign(missingIssuedAt, secret), http.StatusUnprocessableEntity},
		{"missing expiration", sign(missingExpiration, secret), http.StatusUnauthorized},
		{"wrong issuer", sign(wrongIssuer, secret), http.StatusUnauthorized},
		{"future issued-at", sign(futureIssuedAt, secret), http.StatusUnprocessableEntity},
		{"future not-before", sign(futureNotBefore, secret), http.StatusUnauthorized},
		{"near not-before within leeway", sign(nearNotBefore, secret), http.StatusUnprocessableEntity},
		{"invalid validity window", sign(invalidWindow, secret), http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A valid token reaches the endpoint's ID validation without a database.
			response := fiberRequest(t, app, http.MethodGet, "/api/todos/0", nil,
				map[string]string{"Authorization": "Bearer " + tc.token})
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.status)
			}
			if tc.status == http.StatusUnauthorized && !strings.HasPrefix(response.Header.Get("WWW-Authenticate"), "Bearer") {
				t.Error("rejected token is missing its Bearer challenge")
			}
		})
	}
}

func TestJWTSubjectConversion(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	manager, err := security.NewManager(secret, testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, manager), manager).Handler()
	for _, tc := range []struct {
		name, subject string
		status        int
	}{
		{"canonical", testUserID.String(), http.StatusUnprocessableEntity},
		{"uppercase", strings.ToUpper(testUserID.String()), http.StatusUnprocessableEntity},
		{"compact", strings.ReplaceAll(testUserID.String(), "-", ""), http.StatusUnauthorized},
		{"short groups", "1-1-1-1-1", http.StatusUnauthorized},
		{"nil", "00000000-0000-0000-0000-000000000000", http.StatusUnprocessableEntity},
		{"malformed", "not-a-uuid", http.StatusUnauthorized},
		{"missing", "", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			claims := jwt.RegisteredClaims{Issuer: testIssuer, Subject: tc.subject,
				IssuedAt: jwt.NewNumericDate(now.Add(-time.Second)), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute))}
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
			if err != nil {
				t.Fatal(err)
			}
			response := fiberRequest(t, app, http.MethodGet, "/api/todos/0", nil, map[string]string{"Authorization": "Bearer " + token})
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.status)
			}
		})
	}
}

func TestInvalidJWTSubjectIsRejectedBeforeAdminAuthorization(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	manager, err := security.NewManager(secret, testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	claims := security.Claims{Authorities: []string{security.RoleAdmin},
		Issuer: testIssuer, Subject: "not-a-uuid", ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, manager), manager).Handler()
	response := fiberRequest(t, app, http.MethodGet, "/api/admin/users", nil, map[string]string{"Authorization": "Bearer " + token})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(response.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Fatalf("status = %d, challenge = %q", response.StatusCode, response.Header.Get("WWW-Authenticate"))
	}
}
