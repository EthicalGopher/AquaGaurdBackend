package handler

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/report/model"
	"github.com/gofiber/fiber/v3"
)

func TestReportHandlers(t *testing.T) {
	config.SetupTestDB()
	app := fiber.New()

	app.Get("/reports", ListReports)
	app.Post("/reports", func(c fiber.Ctx) error {
		c.Locals("user_id", uint64(1))
		return CreateReport(c)
	})
	app.Get("/reports/:id", GetReportByID)
	app.Post("/reports/:id/comments", AddComment)
	app.Get("/reports/:id/comments", ListComments)

	t.Run("CreateReport", func(t *testing.T) {
		input := model.WaterReportModel{
			Title:       "Test Report",
			Description: "Test Description",
		}
		body, _ := json.Marshal(input)
		req := httptest.NewRequest("POST", "/reports", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("ListReports", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/reports", nil)
		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var reports []model.WaterReportModel
		json.NewDecoder(resp.Body).Decode(&reports)
		if len(reports) == 0 {
			t.Error("Expected at least one report")
		}
	})

	t.Run("AddComment", func(t *testing.T) {
		input := model.CommentModel{
			Text: "Test Comment",
		}
		body, _ := json.Marshal(input)
		req := httptest.NewRequest("POST", "/reports/1/comments", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("ListComments", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/reports/1/comments", nil)
		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var comments []model.CommentModel
		json.NewDecoder(resp.Body).Decode(&comments)
		if len(comments) == 0 {
			t.Error("Expected at least one comment")
		}
	})
}
