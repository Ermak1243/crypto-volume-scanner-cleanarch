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

func TestExchangeService_Add(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		exchange      models.Exchange
		mockSetup     func(*mocks.MockExchangeRepository)
		expectedID    int
		expectedError error
	}{
		{
			name: "Success",
			exchange: models.Exchange{
				Name: "Binance",
			},
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("Add", mock.Anything, models.Exchange{Name: "Binance"}).Return(1, nil)
			},
			expectedID:    1,
			expectedError: nil,
		},
		{
			name: "Empty name",
			exchange: models.Exchange{
				Name: "",
			},
			mockSetup:     func(m *mocks.MockExchangeRepository) {},
			expectedID:    0,
			expectedError: ErrExchangeNameIsEmpty,
		},
		{
			name: "Repository error",
			exchange: models.Exchange{
				Name: "Binance",
			},
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("Add", mock.Anything, models.Exchange{Name: "Binance"}).Return(0, errors.New("db error"))
			},
			expectedID:    0,
			expectedError: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			id, err := svc.Add(context.Background(), tt.exchange)

			assert.Equal(t, tt.expectedID, id)
			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_ByExchangeID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		exchangeID     int
		mockSetup      func(*mocks.MockExchangeRepository)
		expectedResult models.Exchange
		expectedError  error
	}{
		{
			name:       "Success",
			exchangeID: 1,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByExchangeID", mock.Anything, 1).Return(models.Exchange{ID: 1, Name: "Binance"}, nil)
			},
			expectedResult: models.Exchange{ID: 1, Name: "Binance"},
			expectedError:  nil,
		},
		{
			name:           "ID below 1",
			exchangeID:     0,
			mockSetup:      func(m *mocks.MockExchangeRepository) {},
			expectedResult: models.Exchange{},
			expectedError:  ErrExchangeIdBelowOne,
		},
		{
			name:       "Not found",
			exchangeID: 2,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByExchangeID", mock.Anything, 2).Return(models.Exchange{}, errors.New(""))
			},
			expectedResult: models.Exchange{},
			expectedError:  errors.New(""),
		},
		{
			name:       "Repository error",
			exchangeID: 1,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByExchangeID", mock.Anything, 1).Return(models.Exchange{}, errors.New("db error"))
			},
			expectedResult: models.Exchange{},
			expectedError:  errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			exchange, err := svc.ByExchangeID(context.Background(), tt.exchangeID)

			assert.Equal(t, tt.expectedResult, exchange)
			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_ByName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		exchangeName   string
		mockSetup      func(*mocks.MockExchangeRepository)
		expectedResult models.Exchange
		expectedError  error
	}{
		{
			name:         "Success",
			exchangeName: "Binance",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByName", mock.Anything, "Binance").Return(models.Exchange{ID: 1, Name: "Binance"}, nil)
			},
			expectedResult: models.Exchange{ID: 1, Name: "Binance"},
			expectedError:  nil,
		},
		{
			name:           "Empty name",
			exchangeName:   "",
			mockSetup:      func(m *mocks.MockExchangeRepository) {},
			expectedResult: models.Exchange{},
			expectedError:  ErrExchangeNameIsEmpty,
		},
		{
			name:         "Not found",
			exchangeName: "Unknown",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByName", mock.Anything, "Unknown").Return(models.Exchange{}, errors.New(""))
			},
			expectedResult: models.Exchange{},
			expectedError:  errors.New(""),
		},
		{
			name:         "Repository error",
			exchangeName: "Binance",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("ByName", mock.Anything, "Binance").Return(models.Exchange{}, errors.New("db error"))
			},
			expectedResult: models.Exchange{},
			expectedError:  errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			exchange, err := svc.ByName(context.Background(), tt.exchangeName)

			assert.Equal(t, tt.expectedResult, exchange)
			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_All(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		mockSetup      func(*mocks.MockExchangeRepository)
		expectedResult []models.Exchange
		expectedError  error
	}{
		{
			name: "Success with data",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("All", mock.Anything).Return([]models.Exchange{
					{ID: 1, Name: "Binance"},
					{ID: 2, Name: "Coinbase"},
				}, nil)
			},
			expectedResult: []models.Exchange{
				{ID: 1, Name: "Binance"},
				{ID: 2, Name: "Coinbase"},
			},
			expectedError: nil,
		},
		{
			name: "Success empty",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("All", mock.Anything).Return([]models.Exchange{}, nil)
			},
			expectedResult: []models.Exchange{},
			expectedError:  nil,
		},
		{
			name: "Repository error",
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("All", mock.Anything).Return(nil, errors.New("db error"))
			},
			expectedResult: nil,
			expectedError:  errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			exchanges, err := svc.All(context.Background())

			assert.Equal(t, tt.expectedResult, exchanges)
			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_UpdateExchange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		exchange      models.Exchange
		mockSetup     func(*mocks.MockExchangeRepository)
		expectedError error
	}{
		{
			name: "Success",
			exchange: models.Exchange{
				ID:   1,
				Name: "Binance Updated",
			},
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("UpdateExchange", mock.Anything, models.Exchange{
					ID:   1,
					Name: "Binance Updated",
				}).Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "ID below 1",
			exchange: models.Exchange{
				ID:   0,
				Name: "Binance",
			},
			mockSetup:     func(m *mocks.MockExchangeRepository) {},
			expectedError: ErrExchangeIdBelowOne,
		},
		{
			name: "Empty name",
			exchange: models.Exchange{
				ID:   1,
				Name: "",
			},
			mockSetup:     func(m *mocks.MockExchangeRepository) {},
			expectedError: ErrExchangeNameIsEmpty,
		},
		{
			name: "Repository error",
			exchange: models.Exchange{
				ID:   1,
				Name: "Binance",
			},
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("UpdateExchange", mock.Anything, models.Exchange{
					ID:   1,
					Name: "Binance",
				}).Return(errors.New("db error"))
			},
			expectedError: errors.New("db error"),
		},
		{
			name: "Not found",
			exchange: models.Exchange{
				ID:   1,
				Name: "Binance",
			},
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("UpdateExchange", mock.Anything, models.Exchange{
					ID:   1,
					Name: "Binance",
				}).Return(errors.New(""))
			},
			expectedError: errors.New(""),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			err := svc.UpdateExchange(context.Background(), tt.exchange)

			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_DeleteExchange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		exchangeID    int
		mockSetup     func(*mocks.MockExchangeRepository)
		expectedError error
	}{
		{
			name:       "Success",
			exchangeID: 1,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("DeleteExchange", mock.Anything, 1).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:          "ID below 1",
			exchangeID:    0,
			mockSetup:     func(m *mocks.MockExchangeRepository) {},
			expectedError: ErrExchangeIdBelowOne,
		},
		{
			name:       "Repository error",
			exchangeID: 1,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("DeleteExchange", mock.Anything, 1).Return(errors.New("db error"))
			},
			expectedError: errors.New("db error"),
		},
		{
			name:       "Not found",
			exchangeID: 1,
			mockSetup: func(m *mocks.MockExchangeRepository) {
				m.On("DeleteExchange", mock.Anything, 1).Return(errors.New(""))
			},
			expectedError: errors.New(""),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := new(mocks.MockExchangeRepository)
			tt.mockSetup(mockRepo)

			svc := NewExchange(mockRepo, time.Second)
			err := svc.DeleteExchange(context.Background(), tt.exchangeID)

			if tt.expectedError != nil {
				assert.EqualError(t, err, tt.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestExchangeService_ContextTimeout(t *testing.T) {
	t.Parallel()

	mockRepo := new(mocks.MockExchangeRepository)
	// Используем очень маленький таймаут для теста
	svc := NewExchange(mockRepo, time.Millisecond)

	// Настраиваем мок, но вызов должен отмениться из-за таймаута сервиса
	mockRepo.On("All", mock.Anything).
		Return([]models.Exchange{}, context.DeadlineExceeded).
		Run(func(args mock.Arguments) {
			// Небольшая задержка, чтобы симулировать работу
			time.Sleep(time.Millisecond * 600) // Больше таймаута сервиса
		})

	_, err := svc.All(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
	mockRepo.AssertExpectations(t)
}
