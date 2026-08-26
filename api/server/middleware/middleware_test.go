package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cvs/api/server/middleware/mocks"
	"cvs/internal/models"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSetup(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	Setup(app, "*")

	// Проверяем, что middleware добавлены
	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode) // Проверяем, что запрос проходит через middleware
}

func TestIsAuthenticated_Success(t *testing.T) {
	t.Parallel()

	app := fiber.New()

	// Создаем моки
	mockPasetoService := mocks.NewMockPaseto(t)
	mockUserService := mocks.NewMockUser(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	// Настраиваем ожидания для моков
	mockPasetoService.On("Parse", "valid_token").Return(1, 1, nil)
	mockUserService.On("ByUserID", mock.Anything, 1).Return(models.User{
		ID:        1,
		SessionID: 1,
	}, nil)

	// Добавляем middleware
	app.Use(IsAuthenticated(mockPasetoService, mockUserService, appLogger))

	// Добавляем тестовый маршрут
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Делаем запрос с валидным токеном
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer valid_token")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Проверяем, что моки были вызваны
	mockPasetoService.AssertExpectations(t)
	mockUserService.AssertExpectations(t)
}

func TestIsAuthenticated_MissingToken(t *testing.T) {
	t.Parallel()

	app := fiber.New()

	// Создаем моки
	mockPasetoService := mocks.NewMockPaseto(t)
	mockUserService := mocks.NewMockUser(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	// Добавляем middleware
	app.Use(IsAuthenticated(mockPasetoService, mockUserService, appLogger))

	// Добавляем тестовый маршрут
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Делаем запрос без токена
	req := httptest.NewRequest("GET", "/", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Проверяем тело ответа
	var response map[string]string
	json.NewDecoder(resp.Body).Decode(&response)

	assert.NoError(t, err)
	assert.Equal(t, "refresh token is required", response["result"])
}

func TestIsAuthenticated_InvalidToken(t *testing.T) {
	t.Parallel()

	app := fiber.New()

	// Создаем моки
	mockPasetoService := mocks.NewMockPaseto(t)
	mockUserService := mocks.NewMockUser(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	// Настраиваем ожидания для моков
	mockPasetoService.On("Parse", "invalid_token").Return(0, 0, assert.AnError)

	// Добавляем middleware
	app.Use(IsAuthenticated(mockPasetoService, mockUserService, appLogger))

	// Добавляем тестовый маршрут
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Делаем запрос с невалидным токеном
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer invalid_token")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Проверяем тело ответа
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)

	assert.NoError(t, err)
	assert.Equal(t, "invalid token", response.Result)

	// Проверяем, что моки были вызваны
	mockPasetoService.AssertExpectations(t)
}

func TestIsAuthenticated_UserNotFound(t *testing.T) {
	t.Parallel()

	app := fiber.New()

	// Создаем моки
	mockPasetoService := mocks.NewMockPaseto(t)
	mockUserService := mocks.NewMockUser(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	// Настраиваем ожидания для моков
	mockPasetoService.On("Parse", "valid_token").Return(1, 1, nil)
	mockUserService.On("ByUserID", mock.Anything, 1).Return(models.User{}, assert.AnError)

	// Добавляем middleware
	app.Use(IsAuthenticated(mockPasetoService, mockUserService, appLogger))

	// Добавляем тестовый маршрут
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Делаем запрос с валидным токеном, но пользователь не найден
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer valid_token")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Проверяем тело ответа
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)

	assert.NoError(t, err)
	assert.Equal(t, "user not found", response.Result)

	// Проверяем, что моки были вызваны
	mockPasetoService.AssertExpectations(t)
	mockUserService.AssertExpectations(t)
}

func TestIsAuthenticated_SessionMismatch(t *testing.T) {
	t.Parallel()

	app := fiber.New()

	// Создаем моки
	mockPasetoService := mocks.NewMockPaseto(t)
	mockUserService := mocks.NewMockUser(t)
	appLogger := logger.New(logger.Config{Level: "debug", Encoding: "console", IsDev: true})

	// Настраиваем ожидания для моков
	mockPasetoService.On("Parse", "valid_token").Return(1, 1, nil)
	mockUserService.On("ByUserID", mock.Anything, 1).Return(models.User{
		ID:        1,
		SessionID: 2, // SessionID не совпадает с тем, что в токене
	}, nil)

	// Добавляем middleware
	app.Use(IsAuthenticated(mockPasetoService, mockUserService, appLogger))

	// Добавляем тестовый маршрут
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	// Делаем запрос с валидным токеном, но не совпадающей сессией
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer valid_token")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Проверяем тело ответа
	var response models.Response
	json.NewDecoder(resp.Body).Decode(&response)

	assert.NoError(t, err)
	assert.Equal(t, "invalid token", response.Result)

	// Проверяем, что моки были вызваны
	mockPasetoService.AssertExpectations(t)
	mockUserService.AssertExpectations(t)
}
