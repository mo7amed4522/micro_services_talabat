package jwt

import (
	"testing"
	"time"
)

func TestManagerSignAndVerify(t *testing.T) {
	manager := New("test-secret", "talabat.test", time.Minute, time.Hour)
	token, err := manager.SignAccess("user-1", "customer", "customer:read", "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.RegisteredClaims.Subject != "user-1" || claims.Role != "customer" || claims.Scope != "customer:read" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestManagerRejectsWrongIssuer(t *testing.T) {
	manager := New("test-secret", "talabat.test", time.Minute, time.Hour)
	token, err := manager.SignAccess("user-1", "customer", "customer:read", "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	other := New("test-secret", "another-issuer", time.Minute, time.Hour)
	if _, err := other.Verify(token); err == nil {
		t.Fatal("expected wrong issuer to be rejected")
	}
}

func TestManagerRejectsMissingRequiredClaims(t *testing.T) {
	manager := New("test-secret", "talabat.test", time.Minute, time.Hour)
	token, err := manager.Sign("user-1", "", "customer:read", "jti-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Verify(token); err == nil {
		t.Fatal("expected token with missing role claim to be rejected")
	}
}
