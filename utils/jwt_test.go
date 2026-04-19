package utils

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndParseToken(t *testing.T) {
	userID := uint64(123)

	// Test GenerateToken
	token, err := GenerateToken(userID)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}
	if token == "" {
		t.Fatal("Generated token is empty")
	}

	// Test ParseToken
	parsedToken, err := ParseToken(token)
	if err != nil {
		t.Fatalf("Failed to parse token: %v", err)
	}
	if !parsedToken.Valid {
		t.Fatal("Parsed token is invalid")
	}

	// Verify user_id claim
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("Failed to extract claims")
	}
	if uint64(claims["user_id"].(float64)) != userID {
		t.Errorf("Expected user_id %d, got %v", userID, claims["user_id"])
	}
}

func TestParseInvalidToken(t *testing.T) {
	_, err := ParseToken("invalid.token.string")
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}
