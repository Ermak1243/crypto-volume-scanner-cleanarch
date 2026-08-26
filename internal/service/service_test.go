package service

import (
	"cvs/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckUserData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		user        models.User
		expectedErr error
	}{
		{
			name: "valid user data",
			user: models.User{
				Email:    "test@example.com",
				Password: []byte("password123"),
			},
			expectedErr: nil,
		},
		{
			name: "empty email",
			user: models.User{
				Email:    "",
				Password: []byte("password123"),
			},
			expectedErr: ErrEmailIsEmpty,
		},
		{
			name: "empty password",
			user: models.User{
				Email:    "test@example.com",
				Password: []byte(""),
			},
			expectedErr: ErrPasswordIsEmpty,
		},
		{
			name: "invalid email format",
			user: models.User{
				Email:    "invalid-email",
				Password: []byte("password123"),
			},
			expectedErr: ErrEmailInvalidFormat,
		},
		{
			name: "email with valid special characters",
			user: models.User{
				Email:    "test.email+tag@example.com",
				Password: []byte("password123"),
			},
			expectedErr: nil,
		},
		{
			name: "email without domain",
			user: models.User{
				Email:    "test@",
				Password: []byte("password123"),
			},
			expectedErr: ErrEmailInvalidFormat,
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := CheckUserData(tt.user)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestCheckPairData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pairData    models.UserSettings
		expectedErr error
	}{
		{
			name: "valid pair data with slash",
			pairData: models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: nil,
		},
		{
			name: "valid pair data with dash",
			pairData: models.UserSettings{
				PairName:     "BTC-USD",
				ExchangeName: "bybit_futures",
				ExactValue:   50,
				UserID:       1,
			},
			expectedErr: nil,
		},
		{
			name: "valid pair data with underscore",
			pairData: models.UserSettings{
				PairName:     "BTC_USD",
				ExchangeName: "binance_futures",
				ExactValue:   200,
				UserID:       1,
			},
			expectedErr: nil,
		},
		{
			name: "valid pair without separator",
			pairData: models.UserSettings{
				PairName:     "BTCUSDT",
				ExchangeName: "binance_us",
				ExactValue:   75,
				UserID:       1,
			},
			expectedErr: nil,
		},
		{
			name: "empty pair name",
			pairData: models.UserSettings{
				PairName:     "",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name: "empty exchange name",
			pairData: models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: "",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrExchangeNameIsEmpty,
		},
		{
			name: "exact value below one",
			pairData: models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: "binance_spot",
				ExactValue:   0,
				UserID:       1,
			},
			expectedErr: ErrExactValueBelowZero, // Функция возвращает ErrExactValueBelowZero, а не BelowOne
		},
		{
			name: "invalid user id",
			pairData: models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       0,
			},
			expectedErr: ErrIdBelowOne,
		},
		{
			name: "invalid pair format - multiple separators",
			pairData: models.UserSettings{
				PairName:     "BTC//USD",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrPairNameInvalidFormat,
		},
		{
			name: "invalid pair format - starts with separator",
			pairData: models.UserSettings{
				PairName:     "/BTCUSD",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrPairNameInvalidFormat,
		},
		{
			name: "invalid pair format - ends with separator",
			pairData: models.UserSettings{
				PairName:     "BTCUSD/",
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrPairNameInvalidFormat,
		},
		{
			name: "invalid exchange name",
			pairData: models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: "invalid_exchange",
				ExactValue:   100,
				UserID:       1,
			},
			expectedErr: ErrExchangeNameInvalidFormat,
		},
		{
			name: "valid exchange - bybit_spot",
			pairData: models.UserSettings{
				PairName:     "ETH/BTC",
				ExchangeName: "bybit_spot",
				ExactValue:   50,
				UserID:       1,
			},
			expectedErr: nil,
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := CheckPairData(tt.pairData)
			if tt.expectedErr != nil {
				assert.EqualError(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCheckSettingData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		settingData models.UserSettings
		expectedErr error
	}{
		{
			name: "valid setting data",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     1,
				ExactValue: 1,
			},
			expectedErr: nil,
		},
		{
			name: "valid setting data with higher values",
			settingData: models.UserSettings{
				UserID:     100,
				ExchangeID: 5,
				PairID:     25,
				ExactValue: 1000,
			},
			expectedErr: nil,
		},
		{
			name: "invalid pair id - zero",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     0,
				ExactValue: 1,
			},
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name: "invalid pair id - negative",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     -1,
				ExactValue: 1,
			},
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name: "invalid exact value - zero",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     1,
				ExactValue: 0,
			},
			expectedErr: ErrExactValueBelowOne,
		},
		{
			name: "invalid exact value - negative",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     1,
				ExactValue: -5,
			},
			expectedErr: ErrExactValueBelowOne,
		},
		{
			name: "multiple invalid fields - pair id and exact value",
			settingData: models.UserSettings{
				UserID:     1,
				ExchangeID: 1,
				PairID:     0, // Первая ошибка, которая будет возвращена
				ExactValue: 0,
			},
			expectedErr: ErrPairIdBelowOne, // Функция возвращает первую найденную ошибку
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := CheckSettingData(tt.settingData)
			if tt.expectedErr != nil {
				assert.EqualError(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Дополнительные тесты для регулярных выражений
func TestPairRegexValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		pairName string
		isValid  bool
	}{
		{"valid with slash", "BTC/USD", true},
		{"valid with dash", "BTC-USD", true},
		{"valid with underscore", "BTC_USD", true},
		{"valid without separator", "BTCUSDT", true},
		{"valid with numbers", "1INCH/USD", true},
		{"invalid multiple separators", "BTC//USD", false},
		{"invalid starts with separator", "/BTC", false},
		{"invalid ends with separator", "BTC/", false},
		{"invalid special chars", "BTC@USD", false},
		{"invalid spaces", "BTC USD", false},
		{"valid lowercase", "btc/usd", true},
		{"valid mixed case", "Btc/USD", true},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pairData := models.UserSettings{
				PairName:     tt.pairName,
				ExchangeName: "binance_spot",
				ExactValue:   100,
				UserID:       1,
			}

			err := CheckPairData(pairData)
			if tt.isValid {
				assert.NoError(t, err, "Expected %s to be valid", tt.pairName)
			} else {
				assert.Equal(t, ErrPairNameInvalidFormat, err, "Expected %s to be invalid", tt.pairName)
			}
		})
	}
}

func TestExchangeRegexValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		exchangeName string
		isValid      bool
	}{
		{"binance_spot", "binance_spot", true},
		{"binance_futures", "binance_futures", true},
		{"binance_us", "binance_us", true},
		{"bybit_spot", "bybit_spot", true},
		{"bybit_futures", "bybit_futures", true},
		{"invalid exchange", "kraken_spot", false},
		{"invalid format", "binance-spot", false},
		{"case sensitive", "BINANCE_SPOT", false},
		{"extra text", "binance_spot_extra", false},
		{"incomplete", "binance_", false},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pairData := models.UserSettings{
				PairName:     "BTC/USD",
				ExchangeName: tt.exchangeName,
				ExactValue:   100,
				UserID:       1,
			}

			err := CheckPairData(pairData)
			if tt.isValid {
				assert.NoError(t, err, "Expected %s to be valid", tt.exchangeName)
			} else {
				assert.Equal(t, ErrExchangeNameInvalidFormat, err, "Expected %s to be invalid", tt.exchangeName)
			}
		})
	}
}
