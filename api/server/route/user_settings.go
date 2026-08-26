package route

import (
	"cvs/api/server/controller"
	"cvs/internal/exchange"
	"cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// SetupUserSettings sets up user pair routes
func SetupUserSettings(
	group fiber.Router,
	userSettings *service.UserSettings,
	foundVolumes *service.FoundVolume,
	allExchanges *exchange.AllExchanges,
	logger *logger.Logger,
) {
	us := controller.NewUserSettings(
		userSettings,
		foundVolumes,
		allExchanges,
		logger,
	)

	// User settings management routes
	group.Post("/add", us.Add)
	group.Put("/update-exact-value", us.UpdateExactValue)
	group.Get("/all-pairs", us.All)
	group.Delete("/", us.DeletePair)
	group.Get("/found-volumes", us.AllFoundVolumes)
}
