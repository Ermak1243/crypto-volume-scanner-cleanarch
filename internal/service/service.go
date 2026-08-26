package service

import (
	"cvs/internal/models"
	"errors"
	"regexp"
)

// Constants for validation patterns
const (
	pairRegex  = `^[\d\w]+([\-\/\_]{1})?[A-Za-z]+$`
	emailRegex = "^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z])?)*$"
)

// allowedExchanges is a set of valid exchange names.
var allowedExchanges = map[string]struct{}{
	"binance_spot":    {},
	"binance_futures": {},
	"binance_us":      {},
	"bybit_spot":      {},
	"bybit_futures":   {},
}

func isValidExchange(name string) bool {
	_, ok := allowedExchanges[name]
	return ok
}

// Validation error definitions
var (
	ErrEmailIsEmpty              = errors.New("email data is empty")
	ErrPasswordIsEmpty           = errors.New("user password value is empty")
	ErrEmailInvalidFormat        = errors.New("invalid email format")
	ErrPairNameInvalidFormat     = errors.New("invalid pair name format")
	ErrExchangeNameInvalidFormat = errors.New("invalid exchange name format")
	ErrExactValueBelowZero       = errors.New("exact value must be above zero")
	ErrIdBelowOne                = errors.New("id is below 1")
	ErrExchangeIdBelowOne        = errors.New("exchange id is below 1")
	ErrExchangeNameIsEmpty       = errors.New("exchange name is empty")
	ErrPairIdBelowOne            = errors.New("pair id is below 1")
	ErrPairNameIsEmpty           = errors.New("pair name is empty")
	ErrPairsSliceIsEmpty         = errors.New("pairs slice is empty")
	ErrExactValueBelowOne        = errors.New("exact value is below 1")
	ErrExchangePairAlreadyExists = errors.New("exchange-pair relationship already exists")
)

// CheckSettingData validates user settings
func CheckSettingData(settingData models.UserSettings) error {
	if settingData.PairID < 1 {
		return ErrPairIdBelowOne
	}
	if settingData.ExactValue < 1 {
		return ErrExactValueBelowOne
	}
	return nil
}

// CheckUserData validates user credentials
func CheckUserData(user models.User) error {
	if user.Email == "" {
		return ErrEmailIsEmpty
	}
	if len(user.Password) == 0 {
		return ErrPasswordIsEmpty
	}
	if match, _ := regexp.MatchString(emailRegex, user.Email); !match {
		return ErrEmailInvalidFormat
	}
	return nil
}

// CheckUserSettingsData validates trading pair data in user settings
func CheckUserSettingsData(pairData models.UserSettings) error {
	if pairData.UserID < 1 {
		return ErrIdBelowOne
	}
	if pairData.PairName == "" {
		return ErrPairNameIsEmpty
	}
	if pairData.ExchangeName == "" {
		return ErrExchangeNameIsEmpty
	}
	if pairData.ExactValue < 1 {
		return ErrExactValueBelowZero
	}
	return nil
}

// CheckPairData validates trading pair data
func CheckPairData(pairData models.UserSettings) error {
	if pairData.PairName == "" {
		return ErrPairNameIsEmpty
	}
	if pairData.ExchangeName == "" {
		return ErrExchangeNameIsEmpty
	}
	if pairData.ExactValue < 1 {
		return ErrExactValueBelowZero
	}
	if pairData.UserID < 1 {
		return ErrIdBelowOne
	}
	if match, _ := regexp.MatchString(pairRegex, pairData.PairName); !match {
		return ErrPairNameInvalidFormat
	}
	if !isValidExchange(pairData.ExchangeName) {
		return ErrExchangeNameInvalidFormat
	}
	return nil
}
