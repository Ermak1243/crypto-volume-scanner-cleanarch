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

func TestUserService_InsertUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		user        models.User
		mockRepo    func() UserRepository
		expectedID  int
		expectedErr error
	}{
		{
			name: "success",
			user: models.User{
				Email:    "test@example.com",
				Password: []byte("password123"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("InsertUser", mock.Anything, models.User{
					Email:    "test@example.com",
					Password: []byte("password123"),
				}).Return(1, nil)
				return repo
			},
			expectedID:  1,
			expectedErr: nil,
		},
		{
			name: "repository error",
			user: models.User{
				Email:    "test@example.com",
				Password: []byte("password123"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("InsertUser", mock.Anything, models.User{
					Email:    "test@example.com",
					Password: []byte("password123"),
				}).Return(0, errors.New("db error"))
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
			svc := NewUser(repo, time.Second)

			id, err := svc.InsertUser(context.Background(), tt.user)

			assert.Equal(t, tt.expectedID, id)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_UpdatePassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		user        models.User
		mockRepo    func() UserRepository
		expectedErr error
	}{
		{
			name: "success",
			user: models.User{
				ID:       1,
				Password: []byte("newpassword"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("UpdatePassword", mock.Anything, models.User{
					ID:       1,
					Password: []byte("newpassword"),
				}).Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name: "repository error",
			user: models.User{
				ID:       1,
				Password: []byte("newpassword"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("UpdatePassword", mock.Anything, models.User{
					ID:       1,
					Password: []byte("newpassword"),
				}).Return(errors.New("db error"))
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
			svc := NewUser(repo, time.Second)

			err := svc.UpdatePassword(context.Background(), tt.user)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_UpdateRefreshToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		user        models.User
		mockRepo    func() UserRepository
		expectedErr error
	}{
		{
			name: "success",
			user: models.User{
				ID:           1,
				RefreshToken: []byte("new-refresh-token"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("UpdateRefreshToken", mock.Anything, models.User{
					ID:           1,
					RefreshToken: []byte("new-refresh-token"),
				}).Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name: "repository error",
			user: models.User{
				ID:           1,
				RefreshToken: []byte("new-refresh-token"),
			},
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("UpdateRefreshToken", mock.Anything, models.User{
					ID:           1,
					RefreshToken: []byte("new-refresh-token"),
				}).Return(errors.New("db error"))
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
			svc := NewUser(repo, time.Second)

			err := svc.UpdateRefreshToken(context.Background(), tt.user)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		userID      int
		mockRepo    func() UserRepository
		expectedErr error
	}{
		{
			name:   "success",
			userID: 1,
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("DeleteUser", mock.Anything, 1).Return(nil)
				return repo
			},
			expectedErr: nil,
		},
		{
			name:   "repository error",
			userID: 1,
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("DeleteUser", mock.Anything, 1).Return(errors.New("db error"))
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
			svc := NewUser(repo, time.Second)

			err := svc.DeleteUser(context.Background(), tt.userID)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_ByUserID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		userID      int
		mockRepo    func() UserRepository
		expected    models.User
		expectedErr error
	}{
		{
			name:   "success",
			userID: 1,
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("ByUserID", mock.Anything, 1).
					Return(models.User{ID: 1, Email: "test@example.com"}, nil)
				return repo
			},
			expected:    models.User{ID: 1, Email: "test@example.com"},
			expectedErr: nil,
		},
		{
			name:   "not found",
			userID: 2,
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("ByUserID", mock.Anything, 2).
					Return(models.User{}, errors.New("not found"))
				return repo
			},
			expected:    models.User{},
			expectedErr: errors.New("not found"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewUser(repo, time.Second)

			user, err := svc.ByUserID(context.Background(), tt.userID)

			assert.Equal(t, tt.expected, user)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_ByEmail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		email       string
		mockRepo    func() UserRepository
		expected    models.User
		expectedErr error
	}{
		{
			name:  "success",
			email: "test@example.com",
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("ByEmail", mock.Anything, "test@example.com").
					Return(models.User{ID: 1, Email: "test@example.com"}, nil)
				return repo
			},
			expected:    models.User{ID: 1, Email: "test@example.com"},
			expectedErr: nil,
		},
		{
			name:  "not found",
			email: "notfound@example.com",
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("ByEmail", mock.Anything, "notfound@example.com").
					Return(models.User{}, errors.New("not found"))
				return repo
			},
			expected:    models.User{},
			expectedErr: errors.New("not found"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewUser(repo, time.Second)

			user, err := svc.ByEmail(context.Background(), tt.email)

			assert.Equal(t, tt.expected, user)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestUserService_UserIDs(t *testing.T) {
	t.Parallel()

	repo := &mocks.MockUserRepository{}
	svc := NewUser(repo, time.Second)

	// Test empty list
	emptyList, err := svc.UserIDs(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 0, len(emptyList))

	// Test with some data
	svc.SetUserIdIntoMemory(1)
	svc.SetUserIdIntoMemory(2)

	filledList, err := svc.UserIDs(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 2, len(filledList))
	assert.Contains(t, filledList, 1)
	assert.Contains(t, filledList, 2)
}

func TestUserService_SetAndDeleteUserIdFromMemory(t *testing.T) {
	t.Parallel()

	repo := &mocks.MockUserRepository{}
	svc := NewUser(repo, time.Second)

	// Test setting IDs
	svc.SetUserIdIntoMemory(1)
	svc.SetUserIdIntoMemory(2)

	list, err := svc.UserIDs(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 2, len(list))

	// Test deleting IDs
	svc.DeleteUserIdFromMemory(1)
	list, err = svc.UserIDs(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, len(list))
	assert.NotContains(t, list, 1)
	assert.Contains(t, list, 2)
}

func TestUserService_LoadUserIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		mockRepo    func() UserRepository
		expectedIDs []int
		expectedErr error
	}{
		{
			name: "success",
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("AllIDs", mock.Anything).
					Return([]int{1, 2, 3}, nil)
				return repo
			},
			expectedIDs: []int{1, 2, 3},
			expectedErr: nil,
		},
		{
			name: "repository error",
			mockRepo: func() UserRepository {
				repo := &mocks.MockUserRepository{}
				repo.On("AllIDs", mock.Anything).
					Return(nil, errors.New("db error"))
				return repo
			},
			expectedIDs: nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := tt.mockRepo()
			svc := NewUser(repo, time.Second)

			err := svc.LoadUserIDs(context.Background())

			if tt.expectedErr != nil {
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
				// Check if IDs were stored in memory
				ids, err := svc.UserIDs(context.Background())
				assert.NoError(t, err)
				for _, id := range tt.expectedIDs {
					assert.Contains(t, ids, id)
				}
			}
		})
	}
}
