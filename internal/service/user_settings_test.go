package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"cvs/internal/service/mocks"
	"cvs/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserSettingsService_Add(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		settingData models.UserSettings
		mockRepos   func() UserSettingsRepository
		expectedErr error
	}{
		{
			name: "success",
			settingData: models.UserSettings{
				UserID:       1,
				ExchangeName: "binance",
				PairName:     "BTC/USD",
				ExactValue:   100,
			},
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("Add", mock.Anything, models.UserSettings{
					UserID:       1,
					ExchangeName: "binance",
					PairName:     "BTC/USD",
					ExactValue:   100,
				}).Return(nil)


				return settingsRepo
			},
			expectedErr: nil,
		},
		{
			name: "validation error - user id",
			settingData: models.UserSettings{
				UserID:       0,
				ExchangeName: "binance",
				PairName:     "BTC/USD",
				ExactValue:   100,
			},
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrIdBelowOne,
		},
		{
			name: "validation error - empty exchange name",
			settingData: models.UserSettings{
				UserID:       1,
				ExchangeName: "",
				PairName:     "BTC/USD",
				ExactValue:   100,
			},
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrExchangeNameIsEmpty,
		},
		{
			name: "validation error - empty pair name",
			settingData: models.UserSettings{
				UserID:       1,
				ExchangeName: "binance",
				PairName:     "",
				ExactValue:   100,
			},
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name: "validation error - exact value below one",
			settingData: models.UserSettings{
				UserID:       1,
				ExchangeName: "binance",
				PairName:     "BTC/USD",
				ExactValue:   0,
			},
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrExactValueBelowZero,
		},
		{
			name: "repository error",
			settingData: models.UserSettings{
				UserID:       1,
				ExchangeName: "binance",
				PairName:     "BTC/USD",
				ExactValue:   100,
			},
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("Add", mock.Anything, mock.Anything).Return(errors.New("db error"))


				return settingsRepo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			err := svc.Add(context.Background(), tt.settingData)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserSettingsService_UpdateExactValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		userID       int
		exactValue   int
		exchangeName string
		pairName     string
		mockRepos    func() UserSettingsRepository
		expectedErr  error
	}{
		{
			name:         "success",
			userID:       1,
			exactValue:   200,
			exchangeName: "binance",
			pairName:     "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("UpdateExactValue", mock.Anything, 1, 200, "binance", "BTC/USD").Return(nil)


				return settingsRepo
			},
			expectedErr: nil,
		},
		{
			name:         "validation error - user id",
			userID:       0,
			exactValue:   200,
			exchangeName: "binance",
			pairName:     "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrIdBelowOne,
		},
		{
			name:         "validation error - exact value",
			userID:       1,
			exactValue:   0,
			exchangeName: "binance",
			pairName:     "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrExactValueBelowOne,
		},
		{
			name:         "validation error - exchange name",
			userID:       1,
			exactValue:   200,
			exchangeName: "",
			pairName:     "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrExchangeNameIsEmpty,
		},
		{
			name:         "validation error - pair name",
			userID:       1,
			exactValue:   200,
			exchangeName: "binance",
			pairName:     "",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name:         "repository error",
			userID:       1,
			exactValue:   200,
			exchangeName: "binance",
			pairName:     "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("UpdateExactValue", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("db error"))


				return settingsRepo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			err := svc.UpdateExactValue(context.Background(), tt.userID, tt.exactValue, tt.exchangeName, tt.pairName)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserSettingsService_AllByUserID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		userID      int
		mockRepos   func() UserSettingsRepository
		expected    []models.UserSettings
		expectedErr error
	}{
		{
			name:   "success",
			userID: 1,
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("AllByUserID", mock.Anything, 1).
					Return([]models.UserSettings{
						{UserID: 1, ExchangeID: 1, PairID: 1, ExactValue: 100, ExchangeName: "binance", PairName: "BTC/USD"},
						{UserID: 1, ExchangeID: 2, PairID: 3, ExactValue: 200, ExchangeName: "coinbase", PairName: "ETH/USD"},
					}, nil)


				return settingsRepo
			},
			expected: []models.UserSettings{
				{UserID: 1, ExchangeID: 1, PairID: 1, ExactValue: 100, ExchangeName: "binance", PairName: "BTC/USD"},
				{UserID: 1, ExchangeID: 2, PairID: 3, ExactValue: 200, ExchangeName: "coinbase", PairName: "ETH/USD"},
			},
			expectedErr: nil,
		},
		{
			name:   "validation error - user id",
			userID: 0,
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				// Добавляем мок для вызова с userID = 0, который произойдет перед валидацией
				settingsRepo.On("AllByUserID", mock.Anything, 0).
					Return(nil, ErrIdBelowOne)


				return settingsRepo
			},
			expected:    nil,
			expectedErr: ErrIdBelowOne,
		},
		{
			name:   "repository error",
			userID: 1,
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("AllByUserID", mock.Anything, 1).
					Return(nil, errors.New("db error"))


				return settingsRepo
			},
			expected:    nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			result, err := svc.AllByUserID(context.Background(), tt.userID)

			assert.Equal(t, tt.expected, result)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserSettingsService_GetSettingsByExchangeAndPair(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		exchangeID  int
		pairID      int
		mockRepos   func() UserSettingsRepository
		expected    []models.UserSettings
		expectedErr error
	}{
		{
			name:       "success",
			exchangeID: 1,
			pairID:     1,
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("ByExchangeAndPair", mock.Anything, 1, 1).
					Return([]models.UserSettings{
						{UserID: 1, ExchangeID: 1, PairID: 1, ExactValue: 100, ExchangeName: "binance", PairName: "BTC/USD"},
						{UserID: 2, ExchangeID: 1, PairID: 1, ExactValue: 150, ExchangeName: "binance", PairName: "BTC/USD"},
					}, nil)


				return settingsRepo
			},
			expected: []models.UserSettings{
				{UserID: 1, ExchangeID: 1, PairID: 1, ExactValue: 100, ExchangeName: "binance", PairName: "BTC/USD"},
				{UserID: 2, ExchangeID: 1, PairID: 1, ExactValue: 150, ExchangeName: "binance", PairName: "BTC/USD"},
			},
			expectedErr: nil,
		},
		{
			name:       "validation error - exchange id",
			exchangeID: 0,
			pairID:     1,
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expected:    nil,
			expectedErr: ErrExchangeIdBelowOne,
		},
		{
			name:       "validation error - pair id",
			exchangeID: 1,
			pairID:     0,
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expected:    nil,
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name:       "repository error",
			exchangeID: 1,
			pairID:     1,
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("ByExchangeAndPair", mock.Anything, 1, 1).
					Return(nil, errors.New("db error"))


				return settingsRepo
			},
			expected:    nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			result, err := svc.ByExchangeAndPair(context.Background(), tt.exchangeID, tt.pairID)

			assert.Equal(t, tt.expected, result)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserSettingsService_GetSubscribedPairsByExchange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		exchange    string
		mockRepos   func() UserSettingsRepository
		expected    []string
		expectedErr error
	}{
		{
			name:     "success",
			exchange: "binance",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("SubscribedPairsByExchange", mock.Anything, "binance").
					Return([]string{"BTC/USD", "ETH/USD"}, nil)


				return settingsRepo
			},
			expected:    []string{"BTC/USD", "ETH/USD"},
			expectedErr: nil,
		},
		{
			name:     "validation error - empty exchange name",
			exchange: "",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expected:    nil,
			expectedErr: ErrExchangeNameIsEmpty,
		},
		{
			name:     "repository error",
			exchange: "binance",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("SubscribedPairsByExchange", mock.Anything, "binance").
					Return(nil, errors.New("db error"))


				return settingsRepo
			},
			expected:    nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			result, err := svc.SubscribedPairsByExchange(context.Background(), tt.exchange)

			assert.Equal(t, tt.expected, result)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserSettingsService_DeleteSetting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		userID      int
		pairName    string
		mockRepos   func() UserSettingsRepository
		expectedErr error
	}{
		{
			name:     "success",
			userID:   1,
			pairName: "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(nil)


				return settingsRepo
			},
			expectedErr: nil,
		},
		{
			name:     "validation error - user id",
			userID:   0,
			pairName: "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrIdBelowOne,
		},
		{
			name:     "validation error - pair name",
			userID:   1,
			pairName: "",
			mockRepos: func() UserSettingsRepository {
				return &mocks.MockUserSettingsRepository{}
			},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name:     "repository error",
			userID:   1,
			pairName: "BTC/USD",
			mockRepos: func() UserSettingsRepository {
				settingsRepo := &mocks.MockUserSettingsRepository{}
				settingsRepo.On("DeleteSetting", mock.Anything, 1, "BTC/USD").Return(errors.New("db error"))


				return settingsRepo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settingsRepo := tt.mockRepos()
			svc := NewUserSettings(settingsRepo, time.Second)

			err := svc.DeleteSetting(context.Background(), tt.userID, tt.pairName)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}
