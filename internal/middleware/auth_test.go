package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/AquaGaurdBackend/utils"
	"github.com/gofiber/fiber/v3"
)

func TestAuthMiddleware(t *testing.T) {
	app := fiber.New()

	app.Get("/protected", AuthMiddleware, func(c fiber.Ctx) error {
		userID := c.Locals("user_id")
		if userID == nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"user_id": userID})
	})

	// Generate a valid token
	token, _ := utils.GenerateToken(uint64(123))

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "Valid Token",
			authHeader:     "Bearer " + token,
			expectedStatus: fiber.StatusOK,
		},
		{
			name:           "Missing Header",
			authHeader:     "",
			expectedStatus: fiber.StatusUnauthorized,
		},
		{
			name:           "Invalid Format",
			authHeader:     "Token " + token,
			expectedStatus: fiber.StatusUnauthorized,
		},
		{
			name:           "Invalid Token",
			authHeader:     "Bearer abc.def.ghi",
			expectedStatus: fiber.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			resp, _ := app.Test(req)

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}
