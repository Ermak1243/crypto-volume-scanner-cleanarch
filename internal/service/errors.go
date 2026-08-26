package service

import (
	"errors"

	appErr "cvs/internal/errors"
)

// Business-specific sentinel errors
var (
	// User errors
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrUserDeletionFailed = errors.New("user deletion failed")

	// Exchange errors
	ErrExchangeNotFound       = errors.New("exchange not found")
	ErrExchangeAlreadyExists  = errors.New("exchange already exists")
	ErrExchangeDeletionFailed = errors.New("exchange deletion failed")

	// Pair errors
	ErrPairNotFound       = errors.New("pair not found")
	ErrPairAlreadyExists  = errors.New("pair already exists")
	ErrPairDeletionFailed = errors.New("pair deletion failed")

	// User settings errors
	ErrSettingNotFound        = errors.New("user setting not found")
	ErrSettingAlreadyExists   = errors.New("user setting already exists")
	ErrSettingDeletionFailed  = errors.New("user setting deletion failed")
	ErrExchangeOrPairNotFound = errors.New("exchange or pair not found")
)

// MapUserRepositoryError maps repository errors to user-specific business errors
func MapUserRepositoryError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, appErr.ErrNotFound) {
		return ErrUserNotFound
	}
	if errors.Is(err, appErr.ErrAlreadyExists) {
		return ErrUserAlreadyExists
	}

	return err
}

// MapExchangeRepositoryError maps repository errors to exchange-specific business errors
func MapExchangeRepositoryError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, appErr.ErrNotFound) {
		return ErrExchangeNotFound
	}
	if errors.Is(err, appErr.ErrAlreadyExists) {
		return ErrExchangeAlreadyExists
	}

	return err
}

// MapPairRepositoryError maps repository errors to pair-specific business errors
func MapPairRepositoryError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, appErr.ErrNotFound) {
		return ErrPairNotFound
	}
	if errors.Is(err, appErr.ErrAlreadyExists) {
		return ErrPairAlreadyExists
	}

	return err
}

// MapUserSettingsRepositoryError maps repository errors to user settings-specific business errors
func MapUserSettingsRepositoryError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, appErr.ErrNotFound) {
		return ErrSettingNotFound
	}
	if errors.Is(err, appErr.ErrAlreadyExists) {
		return ErrSettingAlreadyExists
	}

	return err
}
