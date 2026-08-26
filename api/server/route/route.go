/*
Package route defines API endpoints and routing for the Crypto Volume Finder application.
*/
package route

import (
	"cvs/api/server/middleware"
	"cvs/internal/exchange"
	"cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// Setup configures all application routes
func Setup(
	app *fiber.App,
	user *service.User,
	userSettings *service.UserSettings,
	paseto *service.Paseto,
	foundVolumes *service.FoundVolume,
	allExchanges *exchange.AllExchanges,
	logger *logger.Logger,
) {
	api := app.Group("/api")

	// Documentation routes
	docs := app.Group("/docs")
	SetupDocs(docs)

	// User routes
	userGroup := api.Group("/user")
	SetupAuth(
		userGroup,
		user,
		paseto,
		logger,
	)

	SetupUser(
		userGroup,
		user,
		paseto,
		allExchanges,
		logger,
	)

	// Protected user settings routes
	settings := userGroup.Group("/settings").Use(middleware.IsAuthenticated(paseto, user, logger))
	SetupUserSettings(
		settings,
		userSettings,
		foundVolumes,
		allExchanges,
		logger,
	)
}
