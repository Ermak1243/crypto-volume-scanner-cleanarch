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

func TestPairService_Add(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pairName    string
		mockRepo    func() PairRepository
		expectedID  int
		expectedErr error
	}{
		{
			name:     "success",
			pairName: "BTC/USD",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("Add", mock.Anything, "BTC/USD").
					Return(1, nil)
				return repo
			},
			expectedID:  1,
			expectedErr: nil,
		},
		{
			name:     "empty name",
			pairName: "",
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedID:  0,
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name:     "repository error",
			pairName: "BTC/USD",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("Add", mock.Anything, "BTC/USD").
					Return(0, errors.New("db error"))
				return repo
			},
			expectedID:  0,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			id, err := svc.Add(context.Background(), tt.pairName)

			assert.Equal(t, tt.expectedID, id)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_AddBatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		exchangeName string
		pairNames    []string
		mockRepo     func() PairRepository
		expectedErr  error
	}{
		{
			name:         "success",
			exchangeName: "binance",
			pairNames:    []string{"BTC/USD", "ETH/USD"},
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("AddBatch", mock.Anything, "binance", []string{"BTC/USD", "ETH/USD"}).
					Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name:         "empty exchange name",
			exchangeName: "",
			pairNames:    []string{"BTC/USD"},
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedErr: ErrExchangeNameIsEmpty,
		},
		{
			name:         "empty pair names",
			exchangeName: "binance",
			pairNames:    []string{},
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedErr: ErrPairsSliceIsEmpty,
		},
		{
			name:         "repository error",
			exchangeName: "binance",
			pairNames:    []string{"BTC/USD", "ETH/USD"},
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("AddBatch", mock.Anything, "binance", []string{"BTC/USD", "ETH/USD"}).
					Return(errors.New("db error"))
				return repo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			err := svc.AddBatch(context.Background(), tt.exchangeName, tt.pairNames)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_ByPairID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pairID      int
		mockRepo    func() PairRepository
		expected    models.Pair
		expectedErr error
	}{
		{
			name:   "success",
			pairID: 1,
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("ByPairID", mock.Anything, 1).
					Return(models.Pair{ID: 1, Name: "BTC/USD"}, nil)
				return repo
			},
			expected:    models.Pair{ID: 1, Name: "BTC/USD"},
			expectedErr: nil,
		},
		{
			name:   "invalid id",
			pairID: 0,
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expected:    models.Pair{},
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name:   "not found",
			pairID: 2,
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("ByPairID", mock.Anything, 2).
					Return(models.Pair{}, errors.New("not found"))
				return repo
			},
			expected:    models.Pair{},
			expectedErr: errors.New("not found"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			pair, err := svc.ByPairID(context.Background(), tt.pairID)

			assert.Equal(t, tt.expected, pair)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_ByName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pairName    string
		mockRepo    func() PairRepository
		expected    models.Pair
		expectedErr error
	}{
		{
			name:     "success",
			pairName: "BTC/USD",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("ByName", mock.Anything, "BTC/USD").
					Return(models.Pair{ID: 1, Name: "BTC/USD"}, nil)
				return repo
			},
			expected:    models.Pair{ID: 1, Name: "BTC/USD"},
			expectedErr: nil,
		},
		{
			name:     "empty name",
			pairName: "",
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expected:    models.Pair{},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name:     "not found",
			pairName: "ETH/USD",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("ByName", mock.Anything, "ETH/USD").
					Return(models.Pair{}, errors.New("not found"))
				return repo
			},
			expected:    models.Pair{},
			expectedErr: errors.New("not found"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			pair, err := svc.ByName(context.Background(), tt.pairName)

			assert.Equal(t, tt.expected, pair)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_All(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		mockRepo    func() PairRepository
		expected    []models.Pair
		expectedErr error
	}{
		{
			name: "success",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("All", mock.Anything).
					Return([]models.Pair{
						{ID: 1, Name: "BTC/USD"},
						{ID: 2, Name: "ETH/USD"},
					}, nil)
				return repo
			},
			expected: []models.Pair{
				{ID: 1, Name: "BTC/USD"},
				{ID: 2, Name: "ETH/USD"},
			},
			expectedErr: nil,
		},
		{
			name: "empty list",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("All", mock.Anything).
					Return([]models.Pair{}, nil)
				return repo
			},
			expected:    []models.Pair{},
			expectedErr: nil,
		},
		{
			name: "repository error",
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("All", mock.Anything).
					Return(nil, errors.New("db error"))
				return repo
			},
			expected:    nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			pairs, err := svc.All(context.Background())

			assert.Equal(t, tt.expected, pairs)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_UpdatePair(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pair        models.Pair
		mockRepo    func() PairRepository
		expectedErr error
	}{
		{
			name: "success",
			pair: models.Pair{ID: 1, Name: "BTC/USD"},
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("UpdatePair", mock.Anything, models.Pair{ID: 1, Name: "BTC/USD"}).
					Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name: "invalid id",
			pair: models.Pair{ID: 0, Name: "BTC/USD"},
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name: "empty name",
			pair: models.Pair{ID: 1, Name: ""},
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedErr: ErrPairNameIsEmpty,
		},
		{
			name: "repository error",
			pair: models.Pair{ID: 1, Name: "BTC/USD"},
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("UpdatePair", mock.Anything, models.Pair{ID: 1, Name: "BTC/USD"}).
					Return(errors.New("db error"))
				return repo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			err := svc.UpdatePair(context.Background(), tt.pair)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestPairService_DeletePair(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pairID      int
		mockRepo    func() PairRepository
		expectedErr error
	}{
		{
			name:   "success",
			pairID: 1,
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("DeletePair", mock.Anything, 1).
					Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name:   "invalid id",
			pairID: 0,
			mockRepo: func() PairRepository {
				return &mocks.MockPairRepository{}
			},
			expectedErr: ErrPairIdBelowOne,
		},
		{
			name:   "repository error",
			pairID: 2,
			mockRepo: func() PairRepository {
				repo := &mocks.MockPairRepository{}
				repo.On("DeletePair", mock.Anything, 2).
					Return(errors.New("db error"))
				return repo
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewPair(repo, time.Second)

			err := svc.DeletePair(context.Background(), tt.pairID)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}
