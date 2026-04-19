package main

import (
	"log"

	"github.com/AquaGaurdBackend/internal/config"
	"github.com/AquaGaurdBackend/internal/handlers"
	"github.com/AquaGaurdBackend/internal/routes"
	"github.com/gofiber/fiber/v3"
)

func server() *fiber.App {
	app := fiber.New()
	
	// Health check
	app.Get("/health", handlers.Health)
	
	// Setup API Routes
	routes.SetupRoutes(app)

	return app
}

func main() {
	// Initialize Database and Run Migrations
	config.InitDB()

	// Start Server
	if err := server().Listen(":8000"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
