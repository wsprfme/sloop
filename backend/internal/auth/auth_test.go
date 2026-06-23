package auth

import (
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestLoginAndValidate(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	s := &Service{
		username:     "admin",
		passwordHash: hash,
		jwtSecret:    []byte("test-jwt-secret-key-32chars!!"),
		attempts:     make(map[string][]time.Time),
	}
	token, err := s.Login("admin", "secret123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.ValidateToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "admin" {
		t.Fatalf("username %q", claims.Username)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	s := &Service{
		username:     "admin",
		passwordHash: hash,
		jwtSecret:    []byte("test-jwt-secret-key-32chars!!"),
		attempts:     make(map[string][]time.Time),
	}
	_, err := s.Login("admin", "wrong", "127.0.0.1")
	if err != ErrInvalidCredentials {
		t.Fatalf("got %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	s := &Service{
		username:     "admin",
		passwordHash: hash,
		jwtSecret:    []byte("test-jwt-secret-key-32chars!!"),
		attempts:     make(map[string][]time.Time),
	}
	ip := "10.0.0.1"
	for i := 0; i < maxAttempts; i++ {
		s.recordAttempt(ip)
	}
	if err := s.checkRateLimit(ip); err != ErrTooManyAttempts {
		t.Fatalf("got %v", err)
	}
}