package route

import (
	"cvs/api/server/controller"
	"cvs/api/server/middleware"
	"cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// SetupAuth sets up authentication-related API routes (public + token refresh)
func SetupAuth(
	group fiber.Router,
	user *service.User,
	paseto *service.Paseto,
	logger *logger.Logger,
) {
	ac := controller.NewAuth(user, paseto, logger)

	authRoutes := group.Group("/auth")
	authRoutes.Post("/signup", ac.Signup)
	authRoutes.Post("/login", ac.Login)
	authRoutes.Get("/tokens", middleware.IsAuthenticated(paseto, user, logger), ac.Tokens)
}
