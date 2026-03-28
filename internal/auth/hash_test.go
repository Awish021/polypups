package auth

import "testing"

func TestHashPasswordAndVerify(t *testing.T) {
	password := "s3cret"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("unexpected hash error: %v", err)
	}

	if hash == password {
		t.Fatalf("expected hashed password to differ from raw password")
	}

	if err := VerifyPassword(hash, password); err != nil {
		t.Fatalf("expected password verification to pass, got %v", err)
	}

	if err := VerifyPassword(hash, "wrong"); err == nil {
		t.Fatalf("expected password verification to fail with wrong password")
	}
}
