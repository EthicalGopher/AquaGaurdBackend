package middleware

import (
	"strings"

	"github.com/AquaGaurdBackend/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware is the JWT authentication middleware.
func AuthMiddleware(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid authorization header format"})
	}

	tokenString := parts[1]
	token, err := utils.ParseToken(tokenString)
	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid or expired token"})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid token claims"})
	}

	// Verify token type
	if claims["type"] != "access" {
		return c.Status(401).JSON(fiber.Map{"error": "Only access tokens are allowed for this resource"})
	}

	// Store user_id in context for handlers
	userID := uint64(claims["user_id"].(float64))
	c.Locals("user_id", userID)

	return c.Next()
}
