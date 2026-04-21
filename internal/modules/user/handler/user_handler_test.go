package handler

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/user/model"
	"github.com/gofiber/fiber/v3"
)

func TestUserHandlers(t *testing.T) {
	config.SetupTestDB()
	app := fiber.New()

	// Register routes for testing
	app.Post("/auth/signup", SignUp)
	app.Post("/auth/signin", SignIn)
	app.Get("/users/profile", func(c fiber.Ctx) error {
		// Mock middleware behavior
		c.Locals("user_id", uint64(1))
		return GetProfile(c)
	})

	t.Run("SignUp", func(t *testing.T) {
		input := map[string]string{
			"name":     "Test User",
			"email":    "test@example.com",
			"password": "password",
		}
		body, _ := json.Marshal(input)
		req := httptest.NewRequest("POST", "/auth/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("SignIn", func(t *testing.T) {
		input := map[string]string{
			"email":    "test@example.com",
			"password": "password",
		}
		body, _ := json.Marshal(input)
		req := httptest.NewRequest("POST", "/auth/signin", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		if result["token"] == "" {
			t.Error("Expected token in response")
		}
	})

	t.Run("GetProfile", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/users/profile", nil)
		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var user model.UserModel
		json.NewDecoder(resp.Body).Decode(&user)
		if user.Email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", user.Email)
		}
	})
}
