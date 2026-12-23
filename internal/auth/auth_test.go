package auth

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidateToken(t *testing.T) {
	svc := &AuthService{JWTSecret: "test-secret-123"}

	tok, err := svc.GenerateToken(42, "alice")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := svc.ValidateToken(tok)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "alice" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// Reject token signed with a different algorithm (alg=none)
	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, &Claims{UserID: 1, Username: "hacker"})
	unsignedStr, err := unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to create unsigned token: %v", err)
	}
	if _, err := svc.ValidateToken(unsignedStr); err == nil {
		t.Fatalf("expected alg=none token to be rejected")
	}
}
