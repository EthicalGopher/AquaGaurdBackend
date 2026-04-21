package routes

import (
	"github.com/AquaGaurdBackend/internal/middleware"
	hotspot "github.com/AquaGaurdBackend/internal/modules/hotspot/handler"
	report "github.com/AquaGaurdBackend/internal/modules/report/handler"
	user "github.com/AquaGaurdBackend/internal/modules/user/handler"
	"github.com/gofiber/fiber/v3"
)

// SetupRoutes registers all API routes to the Fiber app.
func SetupRoutes(app *fiber.App) {
	api := app.Group("/rest/api/v1")

	// Public Routes
	api.Post("/auth/signin", user.SignIn)
	api.Post("/auth/signup", user.SignUp)
	api.Post("/auth/refresh", user.RefreshToken)
	api.Post("/auth/logout", user.Logout)
	api.Post("/auth/verify-email", user.SendVerificationCode)
	api.Post("/auth/verify-code", user.VerifyCode)

	// User Routes (Protected)
	userGroup := api.Group("/users", middleware.AuthMiddleware)
	userGroup.Get("/profile", user.GetProfile)
	userGroup.Put("/profile", user.UpdateProfile)
	userGroup.Delete("/profile", user.DeleteAccount)

	// Report Routes (Protected for create/comment)
	reportGroup := api.Group("/reports")
	reportGroup.Get("/", report.ListReports)              // Publicly viewable
	reportGroup.Get("/:id", report.GetReportByID)         // Publicly viewable
	reportGroup.Get("/:id/comments", report.ListComments) // Publicly viewable

	// Protected Report Routes
	protectedReports := reportGroup.Group("/", middleware.AuthMiddleware)
	protectedReports.Post("/", report.CreateReport)
	protectedReports.Post("/:id/comments", report.AddComment)

	// Hotspot Routes
	hotspotGroup := api.Group("/hotspots")
	hotspotGroup.Get("/", hotspot.ListHotspots)
	hotspotGroup.Post("/", middleware.AuthMiddleware, hotspot.CreateHotspot)
}
