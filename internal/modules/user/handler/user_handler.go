package handler

import (
	"fmt"
	"time"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/user/model"
	"github.com/AquaGaurdBackend/internal/services"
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
	if err := c.Bind().Body(&input); err != nil {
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

// SignUp creates a new user (Signup) and sends a verification code.
func SignUp(c fiber.Ctx) error {
	type SignUpInput struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var input SignUpInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Check if user already exists
	var existingUser model.UserModel
	if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		return c.Status(400).JSON(fiber.Map{"error": "Email already registered"})
	}

	user := model.UserModel{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}

	// Send verification code
	code := services.GenerateCode()
	err := services.SendEmail(services.VerifyRequest{
		Email: input.Email,
		Code:  code,
	})
	if err != nil {
		// Log error but don't fail signup, user can request code again later
		fmt.Printf("Failed to send verification email to %s: %v\n", input.Email, err)
	}

	// Store code in Redis
	config.Client.Mu.Lock()
	defer config.Client.Mu.Unlock()
	if config.Client.Rdb != nil {
		config.Client.Rdb.Set(config.Client.Ctx, "verify:"+input.Email, code, 10*time.Minute)
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "User registered. Please verify your email.",
		"user":    user,
	})
}

// RefreshToken handles generating a new access token using a valid refresh token.
func RefreshToken(c fiber.Ctx) error {
	type RefreshInput struct {
		RefreshToken string `json:"refresh_token"`
	}

	var input RefreshInput
	if err := c.Bind().Body(&input); err != nil {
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

// Logout revokes the refresh token.
func Logout(c fiber.Ctx) error {
	type LogoutInput struct {
		RefreshToken string `json:"refresh_token"`
	}

	var input LogoutInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := config.DB.Where("token = ?", input.RefreshToken).Delete(&model.RefreshTokenModel{}).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not revoke token"})
	}

	return c.SendStatus(200)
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

// UpdateProfile updates the profile of the current authenticated user.
func UpdateProfile(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)

	type UpdateInput struct {
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}

	var input UpdateInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	var user model.UserModel
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	if input.Name != "" {
		user.Name = input.Name
	}
	if input.AvatarURL != "" {
		user.AvatarURL = input.AvatarURL
	}

	if err := config.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update profile"})
	}

	return c.JSON(user)
}

// DeleteAccount deletes the current user account.
func DeleteAccount(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)

	if err := config.DB.Delete(&model.UserModel{}, userID).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete account"})
	}

	// Also delete refresh tokens
	config.DB.Where("user_id = ?", userID).Delete(&model.RefreshTokenModel{})

	return c.SendStatus(200)
}

// SendVerificationCode sends a code to the user's email and stores it in Redis.
func SendVerificationCode(c fiber.Ctx) error {
	type EmailInput struct {
		Email string `json:"email"`
	}
	var input EmailInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	code := services.GenerateCode()
	err := services.SendEmail(services.VerifyRequest{
		Email: input.Email,
		Code:  code,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to send email"})
	}

	// Store code in Redis with 5 minute expiration
	config.Client.Mu.Lock()
	defer config.Client.Mu.Unlock()
	if config.Client.Rdb == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Redis not initialized"})
	}

	err = config.Client.Rdb.Set(config.Client.Ctx, "verify:"+input.Email, code, 5*time.Minute).Err()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to store verification code"})
	}

	return c.JSON(fiber.Map{"message": "Verification code sent"})
}

// VerifyCode checks if the provided code matches the one in Redis.
func VerifyCode(c fiber.Ctx) error {
	type VerifyInput struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	var input VerifyInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	config.Client.Mu.Lock()
	defer config.Client.Mu.Unlock()
	if config.Client.Rdb == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Redis not initialized"})
	}

	storedCode, err := config.Client.Rdb.Get(config.Client.Ctx, "verify:"+input.Email).Result()
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid or expired code"})
	}

	if storedCode != input.Code {
		return c.Status(400).JSON(fiber.Map{"error": "Incorrect verification code"})
	}

	// Mark as verified in DB
	if err := config.DB.Model(&model.UserModel{}).Where("email = ?", input.Email).Update("is_verified", true).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update verification status"})
	}

	// Mark as verified in Redis (optional, could be used by other flows)
	err = config.Client.Rdb.Set(config.Client.Ctx, "verified:"+input.Email, "true", 10*time.Minute).Err()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to mark as verified in cache"})
	}

	return c.JSON(fiber.Map{"message": "Email verified successfully"})
}
