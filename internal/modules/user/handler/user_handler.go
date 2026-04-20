package handler

import (
	"time"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/user/model"
	"github.com/AquaGaurdBackend/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// SignIn handles user login and returns Access and Refresh tokens.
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
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	if !user.CheckPassword(input.Password) {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	accessToken, err := utils.GenerateAccessToken(user.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not generate access token"})
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not generate refresh token"})
	}

	// Store refresh token in database
	dbRefreshToken := model.RefreshTokenModel{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(time.Hour * 24 * 7),
	}
	config.DB.Create(&dbRefreshToken)

	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user":          user,
	})
}

// RefreshToken handles generating a new access token using a valid refresh token.
func RefreshToken(c fiber.Ctx) error {
	type RefreshInput struct {
		RefreshToken string `json:"refresh_token"`
	}

	var input RefreshInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Parse and validate the refresh token
	token, err := utils.ParseToken(input.RefreshToken)
	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid or expired refresh token"})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["type"] != "refresh" {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid token type"})
	}

	userID := uint64(claims["user_id"].(float64))

	// Check if token exists in DB
	var dbToken model.RefreshTokenModel
	if err := config.DB.Where("token = ? AND user_id = ?", input.RefreshToken, userID).First(&dbToken).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Refresh token not found or revoked"})
	}

	// Check expiration
	if time.Now().After(dbToken.ExpiresAt) {
		config.DB.Delete(&dbToken)
		return c.Status(401).JSON(fiber.Map{"error": "Refresh token expired"})
	}

	// Generate new access token
	newAccessToken, err := utils.GenerateAccessToken(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not generate access token"})
	}

	return c.JSON(fiber.Map{
		"access_token": newAccessToken,
	})
}


// GetProfile returns the profile of the current authenticated user.
func GetProfile(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)

	var user model.UserModel
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	return c.JSON(user)
}

// CreateUser creates a new user (Signup)
func CreateUser(c fiber.Ctx) error {
	type CreateUserInput struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var input CreateUserInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	user := model.UserModel{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}

	return c.Status(201).JSON(user)
}
