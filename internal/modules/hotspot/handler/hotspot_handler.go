package handler

import (
	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/modules/hotspot/model"
	"github.com/gofiber/fiber/v3"
)

// ListHotspots returns all community hotspots.
func ListHotspots(c fiber.Ctx) error {
	var hotspots []model.HotspotModel
	if err := config.DB.Find(&hotspots).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch hotspots"})
	}

	return c.JSON(hotspots)
}

// CreateHotspot creates a new community hotspot (Admin/System only ideally)
func CreateHotspot(c fiber.Ctx) error {
	hotspot := new(model.HotspotModel)
	if err := c.Bind().JSON(hotspot); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := config.DB.Create(hotspot).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create hotspot"})
	}

	return c.Status(201).JSON(hotspot)
}
