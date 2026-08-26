package service

import (
	"context"
	"cvs/internal/models"
	"time"
)

// UserSettingsRepository defines the contract for interacting with user settings in the data store
type UserSettingsRepository interface {
	Add(ctx context.Context, settingData models.UserSettings) error
	UpdateExactValue(ctx context.Context, userID, exactValue int, exchangeName, pairName string) error
	AllByUserID(ctx context.Context, userID int) ([]models.UserSettings, error)
	ByExchangeAndPair(ctx context.Context, exchangeID int, pairID int) ([]models.UserSettings, error)
	SubscribedPairsByExchange(ctx context.Context, exchangeName string) ([]string, error)
	DeleteSetting(ctx context.Context, userID int, pairName string) error
}

// UserSettings implements the business logic for working with user settings
type UserSettings struct {
	repo           UserSettingsRepository
	contextTimeout time.Duration
}

// NewUserSettings creates a new user settings service instance
func NewUserSettings(
	repo UserSettingsRepository,
	timeout time.Duration,
) *UserSettings {
	return &UserSettings{
		repo:           repo,
		contextTimeout: timeout,
	}
}

// Add adds a new user setting
func (us *UserSettings) Add(ctx context.Context, settings models.UserSettings) error {
	if err := CheckUserSettingsData(settings); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	if err := us.repo.Add(ctx, settings); err != nil {
		return MapUserSettingsRepositoryError(err)
	}

	return nil
}

// UpdateExactValue updates the target volume value for the specified user pair on the exchange
func (us *UserSettings) UpdateExactValue(ctx context.Context, userID, exactValue int, exchangeName, pairName string) error {
	if userID < 1 {
		return ErrIdBelowOne
	}
	if exactValue < 1 {
		return ErrExactValueBelowOne
	}
	if exchangeName == "" {
		return ErrExchangeNameIsEmpty
	}
	if pairName == "" {
		return ErrPairNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	if err := us.repo.UpdateExactValue(ctx, userID, exactValue, exchangeName, pairName); err != nil {
		return MapUserSettingsRepositoryError(err)
	}

	return nil
}

// SubscribedPairsByExchange returns the list of subscribed pairs for the specified exchange
func (us *UserSettings) SubscribedPairsByExchange(ctx context.Context, exchange string) ([]string, error) {
	if exchange == "" {
		return nil, ErrExchangeNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	pairs, err := us.repo.SubscribedPairsByExchange(ctx, exchange)
	if err != nil {
		return nil, MapUserSettingsRepositoryError(err)
	}

	return pairs, nil
}

// DeleteSetting deletes the user setting for the specified pair
func (us *UserSettings) DeleteSetting(ctx context.Context, userID int, pairName string) error {
	if userID < 1 {
		return ErrIdBelowOne
	}
	if pairName == "" {
		return ErrPairNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	if err := us.repo.DeleteSetting(ctx, userID, pairName); err != nil {
		return MapUserSettingsRepositoryError(err)
	}

	return nil
}

// AllByUserID returns all user settings by their identifier
func (us *UserSettings) AllByUserID(ctx context.Context, userID int) ([]models.UserSettings, error) {
	if userID < 1 {
		return nil, ErrIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	settings, err := us.repo.AllByUserID(ctx, userID)
	if err != nil {
		return nil, MapUserSettingsRepositoryError(err)
	}

	return settings, nil
}

// ByExchangeAndPair returns user settings for the specified exchange and pair
func (us *UserSettings) ByExchangeAndPair(ctx context.Context, exchangeID int, pairID int) ([]models.UserSettings, error) {
	if exchangeID < 1 {
		return nil, ErrExchangeIdBelowOne
	}
	if pairID < 1 {
		return nil, ErrPairIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, us.contextTimeout)
	defer cancel()

	settings, err := us.repo.ByExchangeAndPair(ctx, exchangeID, pairID)
	if err != nil {
		return nil, MapUserSettingsRepositoryError(err)
	}

	return settings, nil
}
