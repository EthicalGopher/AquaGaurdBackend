package handler

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/hotspot/model"
	"github.com/gofiber/fiber/v3"
)

func TestHotspotHandlers(t *testing.T) {
	config.SetupTestDB()
	app := fiber.New()

	app.Get("/hotspots", ListHotspots)
	app.Post("/hotspots", CreateHotspot)

	t.Run("CreateHotspot", func(t *testing.T) {
		input := model.HotspotModel{
			Title:        "Blue Basin Reserve",
			LocationName: "Portland, Oregon",
			Latitude:     45.5152,
			Longitude:    -122.6784,
		}
		body, _ := json.Marshal(input)
		req := httptest.NewRequest("POST", "/hotspots", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("ListHotspots", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/hotspots", nil)
		resp, _ := app.Test(req)

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var hotspots []model.HotspotModel
		json.NewDecoder(resp.Body).Decode(&hotspots)
		if len(hotspots) == 0 {
			t.Error("Expected at least one hotspot")
		}
	})
}
