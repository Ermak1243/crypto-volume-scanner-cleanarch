package route

import (
	_ "cvs/docs" // Swagger docs import

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// SetupDocs sets up documentation routes
func SetupDocs(group fiber.Router) {
	group.Get("/swagger/*", swagger.HandlerDefault) // Swagger UI endpoint
}