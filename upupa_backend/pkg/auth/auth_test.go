// upupa_backend/pkg/auth/auth_test.go
package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidateJWT(t *testing.T) {
	const userID = "user-123"

	tokenString, err := GenerateJWT(userID)
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}
	if tokenString == "" {
		t.Fatalf("expected non-empty token string")
	}

	gotUserID, err := ValidateJWT(tokenString)
	if err != nil {
		t.Fatalf("ValidateJWT failed for valid token: %v", err)
	}
	if gotUserID != userID {
		t.Fatalf("expected userID %q, got %q", userID, gotUserID)
	}
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	if _, err := ValidateJWT("not-a-valid-jwt"); err == nil {
		t.Fatalf("expected error for malformed token")
	}
}

func TestValidateJWT_WrongSigningKey(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	signedWithWrongKey, err := token.SignedString([]byte("wrong_secret_key"))
	if err != nil {
		t.Fatalf("failed to sign token with wrong key: %v", err)
	}

	if _, err := ValidateJWT(signedWithWrongKey); err == nil {
		t.Fatalf("expected error when token is signed with a different key")
	}
}

func TestValidateJWT_UnexpectedSigningMethod(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"user_id": "user-123",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	unsignedToken, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to create none-signed token: %v", err)
	}

	if _, err := ValidateJWT(unsignedToken); err == nil {
		t.Fatalf("expected error for unexpected signing method")
	}
}

func TestValidateJWT_ExpiredToken(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"exp":     time.Now().Add(-1 * time.Hour).Unix(),
		"iat":     time.Now().Add(-2 * time.Hour).Unix(),
	})

	expiredToken, err := token.SignedString([]byte(SECRET_KEY))
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}

	if _, err := ValidateJWT(expiredToken); err == nil {
		t.Fatalf("expected error for expired token")
	}
}

func TestValidateJWT_MissingUserIDClaim(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	})

	tokenWithoutUserID, err := token.SignedString([]byte(SECRET_KEY))
	if err != nil {
		t.Fatalf("failed to sign token without user_id: %v", err)
	}

	if _, err := ValidateJWT(tokenWithoutUserID); err == nil {
		t.Fatalf("expected error when user_id claim is missing")
	}
}
