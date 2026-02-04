package auth

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// Set a dummy JWT secret for testing
	os.Setenv("JWT_SECRET", "test-secret")
	// Run the tests
	code := m.Run()
	// Unset the JWT secret
	os.Unsetenv("JWT_SECRET")
	os.Exit(code)
}

func TestGenerateAndValidateJWT(t *testing.T) {
	userID := "test-user-id"
	email := "test@example.com"
	role := "user"

	tokenString, err := GenerateJWT(userID, email, role)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	claims, err := ValidateJWT(tokenString)
	if err != nil {
		t.Fatalf("Failed to validate JWT: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID to be %s, but got %s", userID, claims.UserID)
	}

	if claims.Email != email {
		t.Errorf("Expected Email to be %s, but got %s", email, claims.Email)
	}

	if claims.Role != role {
		t.Errorf("Expected Role to be %s, but got %s", role, claims.Role)
	}

	// Check expiration time
	expirationTime := GetExpirationTime()
	if claims.ExpiresAt.Time.Sub(expirationTime) > time.Second || expirationTime.Sub(claims.ExpiresAt.Time) > time.Second {
		t.Errorf("Expiration time is not within the expected range")
	}
}

func TestHashPasswordAndCheck(t *testing.T) {
	password := "password123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if !CheckPasswordHash(password, hash) {
		t.Errorf("Password hash check failed for correct password")
	}

	if CheckPasswordHash("wrongpassword", hash) {
		t.Errorf("Password hash check succeeded for incorrect password")
	}
}
