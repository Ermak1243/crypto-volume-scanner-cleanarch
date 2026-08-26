package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cvs/internal/exchange"
	exchangemocks "cvs/internal/exchange/mocks"
	"cvs/api/server/controller/mocks"
	"cvs/internal/models"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Helper functions
func setupUserSettingsController(t *testing.T) (*UserSettings, *mocks.MockUserSettingsService, *mocks.MockFoundVolumesService, *mocks.MockExchangeRegistry, *logger.Logger) {
	userSettingsService := mocks.NewMockUserSettingsService(t)
	foundVolumesService := mocks.NewMockFoundVolumesService(t)
	allExchanges := mocks.NewMockExchangeRegistry(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	ctrl := NewUserSettings(userSettingsService, foundVolumesService, allExchanges, appLogger)

	return ctrl, userSettingsService, foundVolumesService, allExchanges, appLogger
}

func setupUserSettingsApp(ctrl *UserSettings) *fiber.App {
	app := fiber.New()

	// Middleware для симуляции аутентифицированного пользователя
	app.Use(func(c *fiber.Ctx) error {
		user := models.User{
			ID:    1,
			Email: "test@example.com",
		}
		c.Locals("user", user)
		return c.Next()
	})

	// Routes
	app.Post("/api/user/settings/add", ctrl.Add)
	app.Put("/api/user/settings/update-exact-value", ctrl.UpdateExactValue)
	app.Get("/api/user/settings/all-pairs", ctrl.All)
	app.Get("/api/user/settings/found-volumes", ctrl.AllFoundVolumes)
	app.Delete("/api/user/settings", ctrl.DeletePair)

	return app
}

// Test Add
func TestUserSettings_Add_Success(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, allExchanges, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Create mock exchange
	mockExchange := exchangemocks.NewMockExchange(t)
	mockExchange.On("AddPairToSubscribedPairs", "BTC/USD").Return()

	// Mock expectations
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(nil)
	allExchanges.On("Get", "binance_spot").Return(mockExchange)

	// Test data
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "pair added successfully", response.Result)
}

func TestUserSettings_Add_InvalidBody(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Make request with invalid JSON
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid input data", response.Result)
}

func TestUserSettings_Add_EmptyPairName(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations - service.CheckPairData will return error for empty pair name
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(errors.New("pair name is empty"))

	// Test data with empty pair name
	settingsData := models.UserSettings{
		PairName:     "",
		ExchangeName: "binance_spot",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

func TestUserSettings_Add_InvalidPairFormat(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations - service will validate and return error for invalid pair format
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(errors.New("invalid pair name format"))

	// Test data with invalid pair format
	settingsData := models.UserSettings{
		PairName:     "INVALID_PAIR_FORMAT!@#",
		ExchangeName: "binance_spot",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

func TestUserSettings_Add_InvalidExchangeName(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations - service will validate and return error for invalid exchange name
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(errors.New("invalid exchange name format"))

	// Test data with invalid exchange name
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "invalid_exchange",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

func TestUserSettings_Add_ExactValueBelowZero(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations - service will validate and return error for value below zero
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(errors.New("exact value must be above zero"))

	// Test data with exact value below zero
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   0.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

func TestUserSettings_Add_ServiceError(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(errors.New("database error"))

	// Test data
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Test UpdateExactValue
func TestUserSettings_UpdateExactValue_Success(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	userSettingsService.On("UpdateExactValue", mock.Anything, 1, 200, "binance_spot", "BTC/USD").Return(nil)

	// Test data
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   200.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("PUT", "/api/user/settings/update-exact-value", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "pair updated successfully", response.Result)
}

func TestUserSettings_UpdateExactValue_InvalidBody(t *testing.T) {
	t.Parallel()

	ctrl, _, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Make request with invalid JSON
	req := httptest.NewRequest("PUT", "/api/user/settings/update-exact-value", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "invalid input data", response.Result)
}

func TestUserSettings_UpdateExactValue_ServiceError(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	userSettingsService.On("UpdateExactValue", mock.Anything, 1, 200, "binance_spot", "BTC/USD").Return(errors.New("update failed"))

	// Test data
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   200.0,
	}
	body, _ := json.Marshal(settingsData)

	// Make request
	req := httptest.NewRequest("PUT", "/api/user/settings/update-exact-value", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Test GetAllUserSettings
func TestUserSettings_All_Success(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock data
	expectedSettings := []models.UserSettings{
		{
			ID:           1,
			UserID:       1,
			PairName:     "BTC/USD",
			ExchangeName: "binance_spot",
			ExactValue:   100.0,
		},
		{
			ID:           2,
			UserID:       1,
			PairName:     "ETH/USD",
			ExchangeName: "binance_spot",
			ExactValue:   50.0,
		},
	}

	// Mock expectations
	userSettingsService.On("AllByUserID", mock.Anything, 1).Return(expectedSettings, nil)

	// Make request
	req := httptest.NewRequest("GET", "/api/user/settings/all-pairs", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response []models.UserSettings
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Len(t, response, 2)
	assert.Equal(t, "BTC/USD", response[0].PairName)
	assert.Equal(t, "ETH/USD", response[1].PairName)
}

func TestUserSettings_All_ServiceError(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	userSettingsService.On("AllByUserID", mock.Anything, 1).Return(nil, errors.New("database error"))

	// Make request
	req := httptest.NewRequest("GET", "/api/user/settings/all-pairs", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Test GetAllUserFoundVolumes
func TestUserSettings_AllFoundVolumes_Success(t *testing.T) {
	t.Parallel()

	ctrl, _, foundVolumesService, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock data with correct FoundVolume structure
	expectedVolumes := []models.FoundVolume{
		{
			Exchange:        "binance_spot",
			Pair:            "BTC/USD",
			Price:           50000.0,
			Index:           5,
			Difference:      2.5,
			Volume:          1000.0,
			VolumeTimeFound: time.Now(),
			Side:            "ask",
		},
		{
			Exchange:        "binance_spot",
			Pair:            "ETH/USD",
			Price:           3000.0,
			Index:           3,
			Difference:      1.8,
			Volume:          500.0,
			VolumeTimeFound: time.Now(),
			Side:            "bid",
		},
	}

	// Mock expectations
	foundVolumesService.On("All", 1).Return(expectedVolumes, nil)

	// Make request
	req := httptest.NewRequest("GET", "/api/user/settings/found-volumes", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response []models.FoundVolume
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Len(t, response, 2)
	assert.Equal(t, "BTC/USD", response[0].Pair)
	assert.Equal(t, "binance_spot", response[0].Exchange)
	assert.Equal(t, 1000.0, response[0].Volume)
	assert.Equal(t, 50000.0, response[0].Price)
	assert.Equal(t, 5, response[0].Index)
	assert.Equal(t, 2.5, response[0].Difference)
	assert.Equal(t, "ask", response[0].Side)
	assert.Equal(t, "ETH/USD", response[1].Pair)
	assert.Equal(t, "binance_spot", response[1].Exchange)
	assert.Equal(t, 500.0, response[1].Volume)
	assert.Equal(t, 3000.0, response[1].Price)
	assert.Equal(t, 3, response[1].Index)
	assert.Equal(t, 1.8, response[1].Difference)
	assert.Equal(t, "bid", response[1].Side)
}

func TestUserSettings_AllFoundVolumes_ServiceError(t *testing.T) {
	t.Parallel()

	ctrl, _, foundVolumesService, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	foundVolumesService.On("All", 1).Return(nil, errors.New("database error"))

	// Make request
	req := httptest.NewRequest("GET", "/api/user/settings/found-volumes", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "could not retrieve volumes", response.Result)
}

// Test DeletePair
func TestUserSettings_DeletePair_Success(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, foundVolumesService, allExchanges, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Create mock exchange
	mockExchange := exchangemocks.NewMockExchange(t)
	mockExchange.On("DeletePairFromSubscribedPairs", "BTC/USD").Return()
	mockExchange.On("ExchangeName").Return("binance_spot")

	// Mock expectations
	userSettingsService.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(nil)
	allExchanges.On("All").Return([]exchange.Exchange{mockExchange})
	foundVolumesService.On("DeleteFoundVolume", 1, "BTC/USD", "binance_spot").Return()

	// Make request
	req := httptest.NewRequest("DELETE", "/api/user/settings?pair=BTC/USD", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "pair deleted successfully", response.Result)
}

func TestUserSettings_DeletePair_ServiceError(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations
	userSettingsService.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(errors.New("delete failed"))

	// Make request
	req := httptest.NewRequest("DELETE", "/api/user/settings?pair=BTC/USD", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

func TestUserSettings_DeletePair_EmptyPairQuery(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, _, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Mock expectations for empty pair query
	userSettingsService.On("DeleteSetting", mock.Anything, 1, "").Return(errors.New("pair name is required"))

	// Make request without pair query parameter
	req := httptest.NewRequest("DELETE", "/api/user/settings", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	// Verify error response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "internal server error", response.Result)
}

// Integration test for multiple operations
func TestUserSettings_Integration_AddUpdateDelete(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, foundVolumesService, allExchanges, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Create mock exchange
	mockExchange := exchangemocks.NewMockExchange(t)
	mockExchange.On("AddPairToSubscribedPairs", "BTC/USD").Return()
	mockExchange.On("DeletePairFromSubscribedPairs", "BTC/USD").Return()
	mockExchange.On("ExchangeName").Return("binance_spot")

	// Mock expectations for Add
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(nil)
	allExchanges.On("Get", "binance_spot").Return(mockExchange)

	// Mock expectations for Update
	userSettingsService.On("UpdateExactValue", mock.Anything, 1, 200, "binance_spot", "BTC/USD").Return(nil)

	// Mock expectations for Delete
	userSettingsService.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(nil)
	allExchanges.On("All").Return([]exchange.Exchange{mockExchange})
	foundVolumesService.On("DeleteFoundVolume", 1, "BTC/USD", "binance_spot").Return()

	// Test Add
	settingsData := models.UserSettings{
		PairName:     "BTC/USD",
		ExchangeName: "binance_spot",
		ExactValue:   100.0,
	}
	body, _ := json.Marshal(settingsData)

	req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Test Update
	settingsData.ExactValue = 200.0
	body, _ = json.Marshal(settingsData)

	req = httptest.NewRequest("PUT", "/api/user/settings/update-exact-value", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Test Delete
	req = httptest.NewRequest("DELETE", "/api/user/settings?pair=BTC/USD", nil)

	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "pair deleted successfully", response.Result)
}

// Test with multiple exchanges
func TestUserSettings_DeletePair_MultipleExchanges(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, foundVolumesService, allExchanges, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Create mock exchanges
	mockExchange1 := exchangemocks.NewMockExchange(t)
	mockExchange1.On("DeletePairFromSubscribedPairs", "BTC/USD").Return()
	mockExchange1.On("ExchangeName").Return("binance_spot")

	mockExchange2 := exchangemocks.NewMockExchange(t)
	mockExchange2.On("DeletePairFromSubscribedPairs", "BTC/USD").Return()
	mockExchange2.On("ExchangeName").Return("bybit_spot")

	// Mock expectations
	userSettingsService.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(nil)
	allExchanges.On("All").Return([]exchange.Exchange{mockExchange1, mockExchange2})
	foundVolumesService.On("DeleteFoundVolume", 1, "BTC/USD", "binance_spot").Return()
	foundVolumesService.On("DeleteFoundVolume", 1, "BTC/USD", "bybit_spot").Return()

	// Make request
	req := httptest.NewRequest("DELETE", "/api/user/settings?pair=BTC/USD", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify response
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "pair deleted successfully", response.Result)

	// Verify all exchanges were called
	mockExchange1.AssertExpectations(t)
	mockExchange2.AssertExpectations(t)
}

// Test concurrent operations
func TestUserSettings_ConcurrentOperations(t *testing.T) {
	t.Parallel()

	ctrl, userSettingsService, _, allExchanges, _ := setupUserSettingsController(t)
	app := setupUserSettingsApp(ctrl)

	// Create mock exchange
	mockExchange := exchangemocks.NewMockExchange(t)
	mockExchange.On("AddPairToSubscribedPairs", mock.AnythingOfType("string")).Return()

	// Mock expectations - using Any() to handle concurrent calls
	userSettingsService.On("Add", mock.Anything, mock.AnythingOfType("models.UserSettings")).Return(nil)
	allExchanges.On("Get", mock.AnythingOfType("string")).Return(mockExchange)

	// Test concurrent Add operations
	pairs := []string{"BTC/USD", "ETH/USD", "LTC/USD"}

	for _, pair := range pairs {
		t.Run("Add_"+pair, func(t *testing.T) {
			t.Parallel()

			settingsData := models.UserSettings{
				PairName:     pair,
				ExchangeName: "binance_spot",
				ExactValue:   100.0,
			}
			body, _ := json.Marshal(settingsData)

			req := httptest.NewRequest("POST", "/api/user/settings/add", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response models.Response
			json.NewDecoder(resp.Body).Decode(&response)
			assert.Equal(t, "pair added successfully", response.Result)
		})
	}
}
