package auth

import (
	"testing"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/models"
)

func TestPasswordAndJWT(t *testing.T) {
	hash, err := HashPassword("supersecret")
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	if !CheckPassword(hash, "supersecret") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("expected wrong password to fail")
	}

	user := &models.User{ID: 42, Username: "brembo", Role: models.RoleAdmin}
	tok, err := GenerateToken("test-secret-key-32-chars-minimum!!", user, time.Hour)
	if err != nil {
		t.Fatalf("jwt generate error: %v", err)
	}
	claims, err := ParseToken("test-secret-key-32-chars-minimum!!", tok)
	if err != nil {
		t.Fatalf("jwt parse error: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "brembo" || claims.Role != models.RoleAdmin {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
