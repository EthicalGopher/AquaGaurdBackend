package handler

import (
	"strconv"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/report/model"
	"github.com/gofiber/fiber/v3"
)

// CreateReport creates a new water report.
func CreateReport(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint64)
	
	report := new(model.WaterReportModel)
	if err := c.Bind().JSON(report); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	report.AuthorID = userID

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
	reportIDStr := c.Params("id")
	reportID, _ := strconv.ParseUint(reportIDStr, 10, 64)

	comment := new(model.CommentModel)
	if err := c.Bind().JSON(comment); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	comment.ReportID = reportID

	if err := config.DB.Create(comment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to add comment"})
	}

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
