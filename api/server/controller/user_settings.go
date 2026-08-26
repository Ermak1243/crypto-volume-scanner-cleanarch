package controller

import (
	"context"
	"fmt"
	"net/http"

	"cvs/api/server/middleware"
	"cvs/internal/exchange"
	"cvs/internal/models"
	"cvs/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

type UserSettingsService interface {
	Add(ctx context.Context, settingData models.UserSettings) error
	UpdateExactValue(ctx context.Context, userID, exactValue int, exchangeName, pairName string) error
	AllByUserID(ctx context.Context, userID int) ([]models.UserSettings, error)
	DeleteSetting(ctx context.Context, userID int, pairName string) error
}

type FoundVolumesService interface {
	All(userID int) ([]models.FoundVolume, error)
	DeleteFoundVolume(userId int, pairName, exchangeName string)
}

// ExchangeRegistry provides access to individual and all exchanges.
type ExchangeRegistry interface {
	Get(exchangeName string) exchange.Exchange
	All() []exchange.Exchange
}

// UserSettings handles operations related to user settings
type UserSettings struct {
	userSettings UserSettingsService
	foundVolumes FoundVolumesService
	allExchanges ExchangeRegistry
	logger       *logger.Logger
}

// NewUserSettings creates a new instance of UserSettings
func NewUserSettings(
	userSettings UserSettingsService,
	foundVolumes FoundVolumesService,
	allExchanges ExchangeRegistry,
	logger *logger.Logger,
) *UserSettings {
	return &UserSettings{
		userSettings: userSettings,
		foundVolumes: foundVolumes,
		allExchanges: allExchanges,
		logger:       logger,
	}
}

func (us *UserSettings) fail(c *fiber.Ctx, err error, status int, clientMsg string) error {
	us.logger.Error(err)
	return c.Status(status).JSON(models.Response{Result: clientMsg})
}

// @Summary Add a new user pair
// @Description Create a new pair for the authenticated user
// @Tags user-pairs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param pair body models.UserSettings true "User pair data"
// @Success 200 {object} models.Response "Successful response indicating the pair was added"
// @Failure 400 {object} models.Response "Invalid input data"
// @Failure 409 {object} models.Response "Setting already exists"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/settings/add [post]
func (us *UserSettings) Add(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	var pairData models.UserSettings
	pairData.UserID = user.ID

	if err := c.BodyParser(&pairData); err != nil {
		return us.fail(c, err, http.StatusBadRequest, "invalid input data")
	}

	if err := us.userSettings.Add(c.Context(), pairData); err != nil {
		return respondWithServiceError(c, us.logger, err)
	}

	exchange := us.allExchanges.Get(pairData.ExchangeName)
	if exchange == nil {
		us.logger.Error(fmt.Errorf("unknown exchange: %s", pairData.ExchangeName))
		c.Status(http.StatusBadRequest)
		return c.JSON(models.Response{Result: "unknown exchange"})
	}
	exchange.AddPairToSubscribedPairs(pairData.PairName)

	return c.JSON(models.Response{
		Result: "pair added successfully",
	})
}

// @Summary Update the exact value of a user pair
// @Description Update an existing pair for the authenticated user
// @Tags user-pairs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param pair body models.UserSettings true "User pair data"
// @Success 200 {object} models.Response "Successful response indicating the pair was updated"
// @Failure 400 {object} models.Response "Invalid input data"
// @Failure 404 {object} models.Response "Setting not found"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/settings/update-exact-value [put]
func (us *UserSettings) UpdateExactValue(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	var pairData models.UserSettings
	pairData.UserID = user.ID

	if err := c.BodyParser(&pairData); err != nil {
		return us.fail(c, err, http.StatusBadRequest, "invalid input data")
	}

	if err := us.userSettings.UpdateExactValue(c.Context(), pairData.UserID, pairData.ExactValue, pairData.ExchangeName, pairData.PairName); err != nil {
		return respondWithServiceError(c, us.logger, err)
	}

	return c.JSON(models.Response{
		Result: "pair updated successfully",
	})
}

// @Summary Retrieve all pairs for the authenticated user
// @Description Get all user pairs associated with the authenticated user's account
// @Tags user-pairs
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.UserSettings "List of user pairs"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/settings/all-pairs [get]
func (us *UserSettings) All(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	userID := user.ID

	userSettings, err := us.userSettings.AllByUserID(c.Context(), userID)
	if err != nil {
		return respondWithServiceError(c, us.logger, err)
	}

	return c.JSON(userSettings)
}

// @Summary Retrieve all found volumes for the authenticated user
// @Description This endpoint retrieves a list of all found volumes associated with the authenticated user
// @Tags user-pairs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.FoundVolume "Success"
// @Failure 500 {object} models.Response "Internal Server Error"
// @Router /api/user/settings/found-volumes [get]
func (us *UserSettings) AllFoundVolumes(c *fiber.Ctx) error {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	userID := user.ID

	foundVolumes, err := us.foundVolumes.All(userID)
	if err != nil {
		return us.fail(c, err, http.StatusInternalServerError, "could not retrieve volumes")
	}

	return c.JSON(foundVolumes)
}

// @Summary Delete a user pair
// @Description Remove an existing pair for the authenticated user
// @Tags user-pairs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param pair query string true "The pair that should be deleted"
// @Success 200 {object} models.Response "Successful response indicating the pair was deleted"
// @Failure 400 {object} models.Response "Invalid input data"
// @Failure 404 {object} models.Response "Setting not found"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /api/user/settings [delete]
func (us *UserSettings) DeletePair(c *fiber.Ctx) error {
	pair := c.Query("pair")
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return c.JSON(models.Response{Result: "unauthorized"})
	}

	if err := us.userSettings.DeleteSetting(c.Context(), user.ID, pair); err != nil {
		return respondWithServiceError(c, us.logger, err)
	}

	for _, exchange := range us.allExchanges.All() {
		exchange.DeletePairFromSubscribedPairs(pair)
		us.foundVolumes.DeleteFoundVolume(user.ID, pair, exchange.ExchangeName())
	}

	return c.JSON(models.Response{
		Result: "pair deleted successfully",
	})
}
