/*
Package middleware provides essential HTTP middlewares for Fiber applications.
*/
package middleware

import (
	"context"
	"cvs/internal/models"
	appLogger "cvs/pkg/logger"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
)

type Paseto interface {
	Parse(token string) (int, int, error)
}

type User interface {
	ByUserID(ctx context.Context, userID int) (models.User, error)
}

// Client-facing messages for authentication failures.
// They are intentionally generic and must not leak internal details.
const (
	bearerPrefix            = "Bearer "
	msgRefreshTokenRequired = "refresh token is required"
	msgInvalidToken         = "invalid token"
	msgUserNotFound         = "user not found"
)

// unauthorized writes a 401 response with a generic client message.
func unauthorized(c *fiber.Ctx, msg string) error {
	return c.Status(http.StatusUnauthorized).JSON(models.Response{Result: msg})
}

// UserFromContext extracts the authenticated user from Fiber context locals.
func UserFromContext(c *fiber.Ctx) (models.User, bool) {
	user, ok := c.Locals("user").(models.User)
	return user, ok
}

// Setup applies core middlewares to Fiber app
func Setup(server *fiber.App, corsAllowedOrigins string) {
	server.Use(
		cors.New(cors.Config{
			AllowOrigins: corsAllowedOrigins,
			AllowMethods: "POST, GET, DELETE, PUT",
			AllowHeaders: "Accept, Accept-Language, Content-Type, Authorization",
		}),
		fiberLogger.New(),
		limiter.New(limiter.Config{Max: 1000}),
	)
}

// middleware.go
func TokenFromHeader(c *fiber.Ctx) (string, bool) {
	authHeader := c.Get("Authorization")
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		return "", false
	}
	token := strings.TrimPrefix(authHeader, bearerPrefix)
	return token, token != ""
}

// IsAuthenticated verifies JWT tokens and user sessions
func IsAuthenticated(paseto Paseto, user User, log *appLogger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") == "" {
			return unauthorized(c, msgRefreshTokenRequired)
		}

		token, ok := TokenFromHeader(c)
		if !ok {
			return unauthorized(c, msgInvalidToken)
		}

		userID, sessionID, errParse := paseto.Parse(token)
		if errParse != nil {
			log.Error(errParse)
			return unauthorized(c, msgInvalidToken)
		}

		if userID < 1 || sessionID < 1 {
			return unauthorized(c, msgUserNotFound)
		}

		userFromDB, errDB := user.ByUserID(c.Context(), userID)
		if errDB != nil {
			log.Error(errDB)
			return unauthorized(c, msgUserNotFound)
		}

		if sessionID != userFromDB.SessionID {
			return unauthorized(c, msgInvalidToken)
		}

		c.Locals("user", userFromDB)
		return c.Next()
	}
}
