package controller

import (
	"context"
	"net/http"

	"cvs/api/server/middleware"
	"cvs/internal/exchange"
	"cvs/internal/models"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// UserManager is the minimal user service contract needed by User controller.
type UserManager interface {
	RefreshTokenUpdater
	UpdatePassword(ctx context.Context, user models.User) error
	DeleteUser(ctx context.Context, userID int) error
}

// ExchangeLister provides access to all exchanges.
type ExchangeLister interface {
	All() []exchange.Exchange
}

// User handles user-related operations (update, delete)
type User struct {
	user         UserManager
	allExchanges ExchangeLister
	paseto       TokenIssuer
	logger       *logger.Logger
}

// NewUser creates a new instance of User
func NewUser(
	user UserManager,
	paseto TokenIssuer,
	allExchanges ExchangeLister,
	logger *logger.Logger,
) *User {
	return &User{
		user:         user,
		allExchanges: allExchanges,
		paseto:       paseto,
		logger:       logger,
	}
}

func (u *User) fail(c *fiber.Ctx, err error, status int, clientMsg string) error {
	u.logger.Error(err)
	return c.Status(status).JSON(models.Response{Result: clientMsg})
}

// @Summary Update user password
// @Description Update the password for the authenticated user
// @Description Returns the access token, the refresh token, and the time when the access token ceases to be valid
// @Description After the access token has ceased to be valid, you need to send a request along the path "/api/user/auth/tokens" to get a new pair of tokens
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param passwords body models.PasswordUpdate true "Passwords data"
// @Success 200 {object} models.Tokens "New tokens data"
// @Failure 400 {object} models.Response "Invalid password"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/update-password [put]
func (u *User) UpdatePassword(c *fiber.Ctx) error {
	passwordData := models.PasswordUpdate{}

	if err := c.BodyParser(&passwordData); err != nil {
		return u.fail(c, err, http.StatusBadRequest, "invalid request data")
	}

	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	if err := user.ComparePassword(passwordData.OldPassword); err != nil {
		return u.fail(c, err, http.StatusBadRequest, "invalid old password")
	}

	newTokens, err := updateUserTokens(c.Context(), user, u.user, u.paseto)
	if err != nil {
		u.logger.Error(err, zap.Int("user_id", user.ID))
		return c.Status(http.StatusInternalServerError).JSON(models.Response{
			Result: "user update failed",
		})
	}

	if err := user.SetPassword(passwordData.NewPassword); err != nil {
		return u.fail(c, err, http.StatusInternalServerError, "user update failed")
	}

	err = u.user.UpdatePassword(c.Context(), user)
	if err != nil {
		return respondWithServiceError(c, u.logger, err)
	}

	return c.Status(http.StatusOK).JSON(newTokens)
}

// @Summary Delete a user account
// @Description Delete the authenticated user's account
// @Tags users
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} models.Response "Successful response"
// @Failure 404 {object} models.Response "User not found"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user [delete]
func (u *User) DeleteUser(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	err := u.user.DeleteUser(c.Context(), user.ID)
	if err != nil {
		return respondWithServiceError(c, u.logger, err)
	}

	for _, exchange := range u.allExchanges.All() {
		exchange.ClearSubscribedPairsStorage()
	}

	return c.JSON(models.Response{
		Result: "user deleted successfully",
	})
}
