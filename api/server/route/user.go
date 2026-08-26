package route

import (
	"cvs/api/server/controller"
	"cvs/api/server/middleware"
	"cvs/internal/exchange"
	"cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// SetupUser sets up protected user account routes
func SetupUser(
	group fiber.Router,
	user *service.User,
	paseto *service.Paseto,
	allExchanges *exchange.AllExchanges,
	logger *logger.Logger,
) {
	uc := controller.NewUser(user, paseto, allExchanges, logger)

	group.Put("/update-password", middleware.IsAuthenticated(paseto, user, logger), uc.UpdatePassword)
	group.Delete("", middleware.IsAuthenticated(paseto, user, logger), uc.DeleteUser)
}
