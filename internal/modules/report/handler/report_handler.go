package handler

import (
	"strconv"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/report/model"
	userModel "github.com/AquaGaurdBackend/internal/modules/user/model"
	"github.com/gofiber/fiber/v3"
)

// CreateReport creates a new water report.
func CreateReport(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)

	var user userModel.UserModel
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	report := new(model.WaterReportModel)
	if err := c.Bind().JSON(report); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	report.AuthorID = userID
	report.AuthorName = user.Name // Ensure author name comes from DB

	if err := config.DB.Create(&report).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create report"})
	}

	return c.Status(201).JSON(report)
}

// ListReports returns all water reports.
func ListReports(c fiber.Ctx) error {
	var reports []model.WaterReportModel
	if err := config.DB.Find(&reports).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}

	return c.JSON(reports)
}

// GetReportByID returns a single report by its ID.
func GetReportByID(c fiber.Ctx) error {
	id := c.Params("id")
	var report model.WaterReportModel
	if err := config.DB.First(&report, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
	}

	return c.JSON(report)
}

// AddComment adds a comment to a report.
func AddComment(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)
	reportIDStr := c.Params("id")
	reportID, _ := strconv.ParseUint(reportIDStr, 10, 64)

	// Check if report exists
	var report model.WaterReportModel
	if err := config.DB.First(&report, reportID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
	}

	// Fetch user details
	var user userModel.UserModel
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	type CommentInput struct {
		Text string `json:"text"`
	}

	var input CommentInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	comment := model.CommentModel{
		ReportID:     reportID,
		AuthorID:     userID,
		AuthorName:   user.Name,
		AuthorAvatar: user.AvatarURL,
		Text:         input.Text,
	}

	if err := config.DB.Create(&comment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to add comment"})
	}

	// Update comment count on report
	config.DB.Model(&report).Update("comment_count", report.CommentCount+1)

	return c.Status(201).JSON(comment)
}

// ListComments returns all comments for a report.
func ListComments(c fiber.Ctx) error {
	reportID := c.Params("id")
	var comments []model.CommentModel
	if err := config.DB.Where("report_id = ?", reportID).Find(&comments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch comments"})
	}

	return c.JSON(comments)
}
