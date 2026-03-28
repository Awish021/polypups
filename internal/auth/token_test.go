package auth

import (
	"testing"
	"time"
)

func TestTokenMaker(t *testing.T) {
	maker := NewTokenMaker("test-secret", time.Minute)
	token, err := maker.CreateToken(42, "admin")
	if err != nil {
		t.Fatalf("unexpected token creation error: %v", err)
	}

	claims, err := maker.VerifyToken(token)
	if err != nil {
		t.Fatalf("expected token to verify, got %v", err)
	}

	if claims.UserID != 42 {
		t.Fatalf("expected userID 42, got %d", claims.UserID)
	}

	if claims.Role != "admin" {
		t.Fatalf("expected role admin, got %s", claims.Role)
	}

	if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Before(time.Now()) {
		t.Fatalf("expected expiration after now")
	}
}
