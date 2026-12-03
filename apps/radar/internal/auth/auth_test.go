package auth

import (
	"testing"
	"time"
)

func TestHashAndVerifyPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatalf("expected error for short password")
	}

	hash, err := HashPassword("avatar-radar-secure-2026")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !VerifyPassword("avatar-radar-secure-2026", hash) {
		t.Fatalf("expected valid password to verify")
	}
	if VerifyPassword("wrong-password-2026", hash) {
		t.Fatalf("expected wrong password to fail verification")
	}
}

func TestSessionLifecycle(t *testing.T) {
	mgr, err := NewSessionManager("unit-test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewSessionManager failed: %v", err)
	}
	now := time.Now().UTC()
	token, claims, err := mgr.Issue("rezza", "viewer", now)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if claims.Username != "rezza" {
		t.Fatalf("unexpected username %q", claims.Username)
	}

	verified, ok := mgr.Verify(token, now.Add(10*time.Minute))
	if !ok || verified.Username != "rezza" {
		t.Fatalf("expected token to verify before expiry")
	}
	if _, ok := mgr.Verify(token, now.Add(2*time.Hour)); ok {
		t.Fatalf("expected expired token to be rejected")
	}

	mgr.Revoke(token, now.Add(5*time.Minute))
	if _, ok := mgr.Verify(token, now.Add(6*time.Minute)); ok {
		t.Fatalf("expected revoked token to be rejected")
	}
}
