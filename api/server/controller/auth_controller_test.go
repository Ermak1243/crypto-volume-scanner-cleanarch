package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"cvs/api/server/controller/mocks"
	"cvs/internal/models"
	svcErr "cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Helper functions for auth controller tests
func setupAuthController(t *testing.T) (*Auth, *mocks.MockUserRegistrar, *mocks.MockTokenIssuer, *logger.Logger) {
	userService := mocks.NewMockUserRegistrar(t)
	pasetoService := mocks.NewMockTokenIssuer(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	ctrl := NewAuth(userService, pasetoService, appLogger)

	return ctrl, userService, pasetoService, appLogger
}

func setupAuthApp(ctrl *Auth) *fiber.App {
	app := fiber.New()

	// Routes
	app.Post("/api/user/auth/signup", ctrl.Signup)
	app.Post("/api/user/auth/login", ctrl.Login)
	app.Get("/api/user/auth/tokens", func(c *fiber.Ctx) error {
		// Middleware simulation for authenticated user
		user := models.User{
			ID:        1,
			Email:     "test@example.com",
			SessionID: 1,
		}
		user.SetRefreshToken("refresh_token_hash")
		c.Locals("user", user)
		return ctrl.Tokens(c)
	})

	return app
}

// Test Signup
func TestAuth_Signup_Success(t *testing.T) {
	t.Parallel()

	ctrl, userService, jwtService, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Mock expectations
	userService.On("InsertUser", mock.Anything, mock.AnythingOfType("models.User")).Return(1, nil).Once()
	jwtService.On("CreateAccessToken", 1, mock.AnythingOfType("int")).Return("access_token", int64(1234567890), nil).Once()
	jwtService.On("CreateRefreshToken", 1, mock.AnythingOfType("int")).Return("refresh_token", nil).Once()
	userService.On("UpdateRefreshToken", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()

	// Test data
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Tokens
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "access_token", response.Access)
	assert.Equal(t, "refresh_token", response.Refresh)
	assert.Equal(t, int64(1234567890), response.ExpiresAt)
}

func TestAuth_Signup_InvalidBody(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Make request with invalid JSON
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Contains(t, response.Result, "invalid request data")
}

func TestAuth_Signup_EmptyEmail(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Test data with empty email
	userData := models.UserAuth{
		Email:    "",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Contains(t, response.Result, "email")
}

func TestAuth_Signup_InvalidEmailFormat(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Test data with invalid email format
	userData := models.UserAuth{
		Email:    "invalid-email",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid user data", response.Result)
}

func TestAuth_Signup_EmptyPassword(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Test data with empty password
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Contains(t, response.Result, "password")
}

func TestAuth_Signup_SetPasswordError(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Test data that might cause SetPassword to fail
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)

	// Expect either 400 (if SetPassword returns error) or 500 (if it reaches other checks)
	assert.True(t, resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError)
}

func TestAuth_Signup_InsertUserError(t *testing.T) {
	t.Parallel()

	ctrl, userService, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Mock expectations
	userService.On("InsertUser", mock.Anything, mock.AnythingOfType("models.User")).Return(0, errors.New("database error")).Once()

	// Test data
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Test Login
func TestAuth_Login_Success(t *testing.T) {
	t.Parallel()

	ctrl, userService, jwtService, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Create test user
	testUser := models.User{
		ID:    1,
		Email: "test@example.com",
	}
	testUser.SetPassword("password123")

	// Mock expectations
	userService.On("ByEmail", mock.Anything, "test@example.com").Return(testUser, nil).Once()
	jwtService.On("CreateAccessToken", 1, mock.AnythingOfType("int")).Return("access_token", int64(1234567890), nil).Once()
	jwtService.On("CreateRefreshToken", 1, mock.AnythingOfType("int")).Return("refresh_token", nil).Once()
	userService.On("UpdateRefreshToken", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()

	// Test data
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Tokens
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "access_token", response.Access)
	assert.Equal(t, "refresh_token", response.Refresh)
	assert.Equal(t, int64(1234567890), response.ExpiresAt)
}

func TestAuth_Login_UserNotFound(t *testing.T) {
	t.Parallel()

	ctrl, userService, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Mock expectations
	userService.On("ByEmail", mock.Anything, "nonexistent@example.com").Return(models.User{}, svcErr.ErrUserNotFound).Once()

	// Test data
	userData := models.UserAuth{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid credentials", response.Result)
}

func TestAuth_Login_InvalidPassword(t *testing.T) {
	t.Parallel()

	ctrl, userService, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Create test user
	testUser := models.User{
		ID:    1,
		Email: "test@example.com",
	}
	testUser.SetPassword("correctpassword")

	// Mock expectations
	userService.On("ByEmail", mock.Anything, "test@example.com").Return(testUser, nil).Once()

	// Test data with wrong password
	userData := models.UserAuth{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}
	body, _ := json.Marshal(userData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid password", response.Result)
}

// Test Tokens
func TestAuth_Tokens_Success(t *testing.T) {
	t.Parallel()

	ctrl, userService, jwtService, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Mock expectations
	jwtService.On("CreateAccessToken", 1, mock.AnythingOfType("int")).Return("new_access_token", int64(1234567890), nil).Once()
	jwtService.On("CreateRefreshToken", 1, mock.AnythingOfType("int")).Return("new_refresh_token", nil).Once()
	userService.On("UpdateRefreshToken", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()

	// Make request
	req := httptest.NewRequest("GET", "/api/user/auth/tokens", nil)
	req.Header.Set("Authorization", "Bearer refresh_token_hash")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Tokens
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "new_access_token", response.Access)
	assert.Equal(t, "new_refresh_token", response.Refresh)
	assert.Equal(t, int64(1234567890), response.ExpiresAt)
}

func TestAuth_Tokens_InvalidRefreshToken(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _ := setupAuthController(t)
	app := setupAuthApp(ctrl)

	// Make request with invalid refresh token
	req := httptest.NewRequest("GET", "/api/user/auth/tokens", nil)
	req.Header.Set("Authorization", "Bearer invalid_refresh_token")

	resp, err := app.Test(req, 5000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
