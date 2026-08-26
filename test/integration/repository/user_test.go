package repository

import (
	"context"
	irepo "cvs/internal/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository(t *testing.T) {
	db, cleanup := GetTestDB(t)
	defer cleanup()

	repo := irepo.NewUser(db)
	ctx := context.Background()

	t.Run("InsertUser", func(t *testing.T) {
		t.Run("successful_insert", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)
			assert.Greater(t, userID, 0)
		})

		t.Run("duplicate_email", func(t *testing.T) {
			user := CreateTestUser(t)
			_, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			_, err = repo.InsertUser(ctx, user)
			assert.Error(t, err)
		})

		t.Run("empty_email", func(t *testing.T) {
			user := CreateTestUser(t)
			user.Email = ""
			_, err := repo.InsertUser(ctx, user)
			assert.Error(t, err)
		})
	})

	t.Run("GetUser", func(t *testing.T) {
		t.Run("get_by_id_existing", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			foundUser, err := repo.ByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Equal(t, userID, foundUser.ID)
			assert.Equal(t, user.Email, foundUser.Email)
		})

		t.Run("get_by_email_existing", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			foundUser, err := repo.ByEmail(ctx, user.Email)
			require.NoError(t, err)
			assert.Equal(t, userID, foundUser.ID)
			assert.Equal(t, user.Email, foundUser.Email)
		})

		t.Run("get_all_ids", func(t *testing.T) {
			var insertedIDs []int
			for i := 0; i < 3; i++ {
				user := CreateTestUser(t)
				userID, err := repo.InsertUser(ctx, user)
				require.NoError(t, err)
				insertedIDs = append(insertedIDs, userID)
			}

			allIDs, err := repo.AllIDs(ctx)
			require.NoError(t, err)

			for _, insertedID := range insertedIDs {
				assert.Contains(t, allIDs, insertedID)
			}
		})
	})

	t.Run("UpdateUser", func(t *testing.T) {
		t.Run("update_password_successful", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			user.ID = userID
			user.Password = []byte("newhashedpassword")
			user.RefreshToken = []byte("newrefreshtoken")
			user.SessionID = 54321

			err = repo.UpdatePassword(ctx, user)
			require.NoError(t, err)

			updatedUser, err := repo.ByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Equal(t, user.SessionID, updatedUser.SessionID)
		})

		t.Run("update_refresh_token_successful", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			user.ID = userID
			user.RefreshToken = []byte("updatedrefreshtoken")
			user.SessionID = 67890

			err = repo.UpdateRefreshToken(ctx, user)
			require.NoError(t, err)

			updatedUser, err := repo.ByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Equal(t, user.SessionID, updatedUser.SessionID)
		})
	})

	t.Run("DeleteUser", func(t *testing.T) {
		t.Run("delete_successful", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := repo.InsertUser(ctx, user)
			require.NoError(t, err)

			err = repo.DeleteUser(ctx, userID)
			require.NoError(t, err)

			_, err = repo.ByUserID(ctx, userID)
			assert.Error(t, err)
		})
	})
}
