package handler

import (
	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/user/model"
	"github.com/AquaGaurdBackend/utils"
	"github.com/gofiber/fiber/v3"
)

// SignIn handles user login and returns a JWT token.
func SignIn(c fiber.Ctx) error {
	type LoginInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var input LoginInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	var user model.UserModel
	// Simplified login: just find by email for now
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	// In a real app, verify the password hash here
	// if !verifyPassword(user.Password, input.Password) { ... }

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not generate token"})
	}

	return c.JSON(fiber.Map{"token": token, "user": user})
}

// GetProfile returns the profile of the current authenticated user.
func GetProfile(c fiber.Ctx) error {
	userID := c.Locals("user_id")

	var user model.UserModel
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	return c.JSON(user)
}

// CreateUser creates a new user (Signup)
func CreateUser(c fiber.Ctx) error {
	user := new(model.UserModel)
	if err := c.Bind().JSON(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := config.DB.Create(user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}

	return c.Status(201).JSON(user)
}
