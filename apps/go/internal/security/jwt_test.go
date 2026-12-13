package security

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestIssueIncludesSortedAuthorities(t *testing.T) {
	manager, err := NewManager("0123456789abcdef0123456789abcdef", "todo-runtime-benchmark", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := manager.Issue(uuid.MustParse("11111111-1111-4111-8111-111111111111"), time.Now(), RoleUser, RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	claims := &Claims{}
	_, _, err = jwt.NewParser().ParseUnverified(token, claims)
	if err != nil {
		t.Fatal(err)
	}
	if claims.IssuedAt == nil || claims.NotBefore == nil || !claims.IssuedAt.Equal(claims.NotBefore.Time) {
		t.Fatalf("issued-at = %v, not-before = %v", claims.IssuedAt, claims.NotBefore)
	}
	encoded, err := json.Marshal(claims.Authorities)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `["ROLE_ADMIN","ROLE_USER"]` || claims.Subject != "11111111-1111-4111-8111-111111111111" || claims.Issuer != "todo-runtime-benchmark" {
		t.Fatalf("claims subject = %q, issuer = %q, authorities = %s", claims.Subject, claims.Issuer, encoded)
	}
}

func TestNewManagerRejectsInvalidSettings(t *testing.T) {
	for _, test := range []struct {
		secret string
		issuer string
		ttl    int32
	}{
		{"too-short", "test-issuer", 1800},
		{strings.Repeat(" ", 32), "test-issuer", 1800},
		{"0123456789abcdef0123456789abcdef", " ", 1800},
		{"0123456789abcdef0123456789abcdef", "test-issuer", 0},
	} {
		if _, err := NewManager(test.secret, test.issuer, test.ttl, 604800); err == nil {
			t.Errorf("NewManager accepted invalid settings: issuer=%q ttl=%d", test.issuer, test.ttl)
		}
	}
	if _, err := NewManager("0123456789abcdef0123456789abcdef", "test-issuer", 1800, 0); err == nil {
		t.Error("NewManager accepted a non-positive refresh token lifetime")
	}
}

func TestBcryptCostTenUsesSharedTwoAVariant(t *testing.T) {
	password := []byte("benchmark123")
	hash, err := bcrypt.GenerateFromPassword(password, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(hash), "$2a$10$") {
		t.Fatalf("bcrypt hash prefix = %q", string(hash[:7]))
	}
	if err := bcrypt.CompareHashAndPassword(hash, password); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("incorrect")); err == nil {
		t.Fatal("incorrect password accepted")
	}
	cost, err := bcrypt.Cost(hash)
	if err != nil || cost != 10 {
		t.Fatalf("cost = %d, err=%v", cost, err)
	}
}

func TestSharedPostgresSeedPasswordHash(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	seedPath := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "../../../../infra/postgres/init/002_seed.sql"))
	seedSQL, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`\('benchuser0001', '([^']+)'\)`).FindSubmatch(seedSQL)
	if len(match) != 2 {
		t.Fatal("seed hash missing")
	}
	hash := match[1]
	if !strings.HasPrefix(string(hash), "$2a$10$") {
		t.Fatalf("seed hash prefix = %q", string(hash[:7]))
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("benchmark123")); err != nil {
		t.Fatalf("seed password verification failed: %v", err)
	}
	cost, err := bcrypt.Cost(hash)
	if err != nil || cost != 10 {
		t.Fatalf("seed hash cost = %d, err=%v", cost, err)
	}
}
