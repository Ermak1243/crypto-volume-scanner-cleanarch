package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"cvs/internal/exchange"
	exchangemocks "cvs/internal/exchange/mocks"
	"cvs/api/server/controller/mocks"
	"cvs/internal/models"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Helper functions for user controller tests
func setupUserController(t *testing.T) (*User, *mocks.MockUserManager, *mocks.MockTokenIssuer, *mocks.MockExchangeLister, *logger.Logger) {
	userService := mocks.NewMockUserManager(t)
	pasetoService := mocks.NewMockTokenIssuer(t)
	allExchanges := mocks.NewMockExchangeLister(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	ctrl := NewUser(userService, pasetoService, allExchanges, appLogger)

	return ctrl, userService, pasetoService, allExchanges, appLogger
}

func setupUserApp(ctrl *User) *fiber.App {
	app := fiber.New()

	// Routes
	app.Put("/api/user/update-password", func(c *fiber.Ctx) error {
		// Middleware simulation for authenticated user
		user := models.User{
			ID:        1,
			Email:     "test@example.com",
			SessionID: 1,
		}
		user.SetPassword("password123")
		user.SetRefreshToken("refresh_token_hash")

		c.Locals("user", user)
		return ctrl.UpdatePassword(c)
	})
	app.Delete("/api/user", func(c *fiber.Ctx) error {
		// Middleware simulation for authenticated user
		user := models.User{
			ID:        1,
			Email:     "test@example.com",
			SessionID: 1,
		}
		c.Locals("user", user)
		return ctrl.DeleteUser(c)
	})

	return app
}

// Test UpdatePassword
func TestUser_UpdatePassword_Success(t *testing.T) {
	t.Parallel()

	ctrl, userService, jwtService, _, _ := setupUserController(t)
	app := setupUserApp(ctrl)

	// Mock expectations
	jwtService.On("CreateAccessToken", 1, mock.AnythingOfType("int")).Return("new_access_token", int64(1234567890), nil).Once()
	jwtService.On("CreateRefreshToken", 1, mock.AnythingOfType("int")).Return("new_refresh_token", nil).Once()
	userService.On("UpdateRefreshToken", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()
	userService.On("UpdatePassword", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()

	// Test data
	passwordData := models.PasswordUpdate{
		OldPassword: "password123",
		NewPassword: "newpassword123",
	}
	body, _ := json.Marshal(passwordData)

	// Make request
	req := httptest.NewRequest("PUT", "/api/user/update-password", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "access_token")

	resp, err := app.Test(req, 30000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Tokens
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "new_access_token", response.Access)
	assert.Equal(t, "new_refresh_token", response.Refresh)
	assert.Equal(t, int64(1234567890), response.ExpiresAt)
}

func TestUser_UpdatePassword_InvalidOldPassword(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _, _ := setupUserController(t)
	app := setupUserApp(ctrl)

	// Test data with wrong old password
	passwordData := models.PasswordUpdate{
		OldPassword: "wrongpassword",
		NewPassword: "newpassword123",
	}
	body, _ := json.Marshal(passwordData)

	// Make request
	req := httptest.NewRequest("PUT", "/api/user/update-password", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "access_token")

	resp, err := app.Test(req, 30000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid old password", response.Result)
}

func TestUser_UpdatePassword_UpdateError(t *testing.T) {
	t.Parallel()

	ctrl, userService, jwtService, _, _ := setupUserController(t)
	app := setupUserApp(ctrl)

	// Mock expectations
	jwtService.On("CreateAccessToken", 1, mock.AnythingOfType("int")).Return("new_access_token", int64(1234567890), nil).Once()
	jwtService.On("CreateRefreshToken", 1, mock.AnythingOfType("int")).Return("new_refresh_token", nil).Once()
	userService.On("UpdateRefreshToken", mock.Anything, mock.AnythingOfType("models.User")).Return(nil).Once()
	userService.On("UpdatePassword", mock.Anything, mock.AnythingOfType("models.User")).Return(errors.New("database error")).Once()

	// Test data
	passwordData := models.PasswordUpdate{
		OldPassword: "password123",
		NewPassword: "newpassword123",
	}
	body, _ := json.Marshal(passwordData)

	// Make request
	req := httptest.NewRequest("PUT", "/api/user/update-password", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "access_token")

	resp, err := app.Test(req, 30000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Test DeleteUser
func TestUser_DeleteUser_Success(t *testing.T) {
	t.Parallel()

	ctrl, userService, _, allExchanges, _ := setupUserController(t)
	app := setupUserApp(ctrl)

	// Create mock exchange
	mockExchange := exchangemocks.NewMockExchange(t)
	mockExchange.On("ClearSubscribedPairsStorage").Return().Once()

	// Mock expectations
	userService.On("DeleteUser", mock.Anything, 1).Return(nil).Once()
	allExchanges.On("All").Return([]exchange.Exchange{mockExchange}).Once()

	// Make request
	req := httptest.NewRequest("DELETE", "/api/user", nil)
	req.Header.Set("Authorization", "access_token")

	resp, err := app.Test(req, 30000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "user deleted successfully", response.Result)
}

func TestUser_DeleteUser_DatabaseError(t *testing.T) {
	t.Parallel()

	ctrl, userService, _, _, _ := setupUserController(t)
	app := setupUserApp(ctrl)

	// Mock expectations
	userService.On("DeleteUser", mock.Anything, 1).Return(errors.New("database error")).Once()

	// Make request
	req := httptest.NewRequest("DELETE", "/api/user", nil)
	req.Header.Set("Authorization", "access_token")

	resp, err := app.Test(req, 30000)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}
