package middleware

import (
	"testing"
	"time"

	"baldsquad/server/internal/models"
)

func TestGenerateAndParseToken(t *testing.T) {
	user := models.User{ID: 7, Username: "alice", TokenVersion: 3}
	token, err := GenerateToken(user, "secret", time.Hour)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	claims, err := ParseToken(token, "secret")
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.UserID != 7 || claims.Username != "alice" || claims.TokenVersion != 3 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := ParseToken(token, "other-secret"); err == nil {
		t.Fatalf("expected error with wrong secret")
	}
	if _, err := ParseToken(token+"x", "secret"); err == nil {
		t.Fatalf("expected error with tampered token")
	}
}

func TestTokenVersionNormalizesLegacyUsers(t *testing.T) {
	if TokenVersion(models.User{}) != 1 {
		t.Fatalf("zero token version should normalize to 1")
	}
	if TokenVersion(models.User{TokenVersion: 5}) != 5 {
		t.Fatalf("explicit token version should be kept")
	}
}
