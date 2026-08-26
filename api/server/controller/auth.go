package controller

import (
	"context"
	"errors"
	"net/http"

	"cvs/api/server/middleware"
	"cvs/internal/models"
	"cvs/internal/service"
	svcErr "cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// UserRegistrar is the minimal user service contract needed by Auth controller.
type UserRegistrar interface {
	RefreshTokenUpdater
	InsertUser(ctx context.Context, user models.User) (int, error)
	ByEmail(ctx context.Context, email string) (models.User, error)
}

// Auth handles authentication-related operations (signup, login, token refresh)
type Auth struct {
	user   UserRegistrar
	paseto TokenIssuer
	logger *logger.Logger
}

// NewAuth creates a new instance of Auth
func NewAuth(user UserRegistrar, paseto TokenIssuer, logger *logger.Logger) *Auth {
	return &Auth{
		user:   user,
		paseto: paseto,
		logger: logger,
	}
}

func (a *Auth) fail(c *fiber.Ctx, err error, status int, clientMsg string) error {
	a.logger.Error(err)
	return c.Status(status).JSON(models.Response{Result: clientMsg})
}

// @Summary Sign up a new user
// @Description Create a new user account with email and password
// @Description Returns the access token, the refresh token, and the time when the access token ceases to be valid
// @Description After the access token has ceased to be valid, you need to send a request along the path "/api/user/auth/tokens" to get a new pair of tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param user body models.UserAuth true "User registration data"
// @Success 200 {object} models.Tokens "Successful response with tokens data"
// @Failure 400 {object} models.Response "Invalid input data"
// @Failure 409 {object} models.Response "User already exists"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/auth/signup [post]
func (a *Auth) Signup(c *fiber.Ctx) error {
	newUserData := models.UserAuth{}

	if err := c.BodyParser(&newUserData); err != nil {
		return a.fail(c, err, http.StatusBadRequest, "invalid request data")
	}

	if newUserData.Password == "" || newUserData.Email == "" {
		return c.Status(http.StatusBadRequest).JSON(models.Response{
			Result: "email or password data is invalid",
		})
	}

	user := models.User{
		Email: newUserData.Email,
	}

	if err := user.SetPassword(newUserData.Password); err != nil {
		return a.fail(c, err, http.StatusBadRequest, "invalid password data")
	}

	if err := service.CheckUserData(user); err != nil {
		return a.fail(c, err, http.StatusBadRequest, "invalid user data")
	}

	user.SessionID = 1

	userId, err := a.user.InsertUser(c.Context(), user)
	if err != nil {
		return respondWithServiceError(c, a.logger, err)
	}

	user.ID = userId

	tokensData, err := updateUserTokens(c.Context(), user, a.user, a.paseto)
	if err != nil {
		return a.fail(c, err, http.StatusInternalServerError, "registration failed")
	}

	return c.Status(http.StatusOK).JSON(tokensData)
}

// @Summary Log in a user
// @Description Authenticate a user and issue tokens if successful
// @Tags auth
// @Accept json
// @Produce json
// @Param user body models.UserAuth true "User login data"
// @Success 200 {object} models.Tokens "New tokens data"
// @Failure 400 {object} models.Response "Invalid input data"
// @Failure 401 {object} models.Response "User not found"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/auth/login [post]
func (a *Auth) Login(c *fiber.Ctx) error {
	userDataRequest := models.UserAuth{}

	if err := c.BodyParser(&userDataRequest); err != nil {
		return a.fail(c, err, http.StatusBadRequest, "invalid request data")
	}

	userFromDB, err := a.user.ByEmail(c.Context(), userDataRequest.Email)
	if err != nil {
		if errors.Is(err, svcErr.ErrUserNotFound) {
			return a.fail(c, err, http.StatusUnauthorized, "invalid credentials")
		}
		return respondWithServiceError(c, a.logger, err)
	}

	if err := userFromDB.ComparePassword(userDataRequest.Password); err != nil {
		return a.fail(c, err, http.StatusBadRequest, "invalid password")
	}

	newTokens, err := updateUserTokens(c.Context(), userFromDB, a.user, a.paseto)
	if err != nil {
		return a.fail(c, err, http.StatusInternalServerError, "login failed")
	}

	return c.Status(http.StatusOK).JSON(newTokens)
}

// @Summary Get new tokens
// @Description Retrieve new access and refresh tokens for the authenticated user
// @Tags auth
// @Param Authorization header string true "Refresh token"
// @Success 200 {object} models.Tokens "Successful response with new tokens"
// @Failure 401 {object} models.Response "Invalid refresh token"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/auth/tokens [get]
func (a *Auth) Tokens(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	refreshToken, ok := middleware.TokenFromHeader(c)
	if !ok {
		return a.fail(c, errors.New("missing or malformed bearer token"), http.StatusUnauthorized, "invalid token")
	}

	if err := user.CompareRefreshToken(refreshToken); err != nil {
		return a.fail(c, err, http.StatusUnauthorized, "invalid token")
	}

	newTokens, err := updateUserTokens(c.Context(), user, a.user, a.paseto)
	if err != nil {
		return a.fail(c, err, http.StatusInternalServerError, "token refresh failed")
	}

	return c.JSON(newTokens)
}
