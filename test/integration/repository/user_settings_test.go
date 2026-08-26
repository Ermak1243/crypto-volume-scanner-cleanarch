package repository

import (
	"context"
	"cvs/internal/models"
	irepo "cvs/internal/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserSettingsRepository(t *testing.T) {
	db, cleanup := GetTestDB(t)
	defer cleanup()

	userRepo := irepo.NewUser(db)
	exchangeRepo := irepo.NewExchange(db)
	pairRepo := irepo.NewPair(db)
	usRepo := irepo.NewUserSettings(db)
	ctx := context.Background()

	t.Run("Add", func(t *testing.T) {
		t.Run("successful_add", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			exchange := CreateTestExchange(t)
			_, err = exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			pair := CreateTestPair(t)
			_, err = pairRepo.Add(ctx, pair.Name)
			require.NoError(t, err)

			userSetting := models.UserSettings{
				UserID:       userID,
				ExchangeName: exchange.Name,
				PairName:     pair.Name,
				ExactValue:   100,
			}

			err = usRepo.Add(ctx, userSetting)
			require.NoError(t, err)

			settings, err := usRepo.AllByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Len(t, settings, 1)
			assert.Equal(t, userSetting.ExactValue, settings[0].ExactValue)
			assert.Equal(t, exchange.Name, settings[0].ExchangeName)
			assert.Equal(t, pair.Name, settings[0].PairName)
		})
	})

	t.Run("Get", func(t *testing.T) {
		t.Run("get_all_user_settings", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			var expectedSettings []models.UserSettings
			for i := 0; i < 3; i++ {
				exchange := CreateTestExchange(t)
				exchangeID, err := exchangeRepo.Add(ctx, exchange)
				require.NoError(t, err)

				pair := CreateTestPair(t)
				pairID, err := pairRepo.Add(ctx, pair.Name)
				require.NoError(t, err)

				userSetting := models.UserSettings{
					UserID:       userID,
					ExchangeName: exchange.Name,
					PairName:     pair.Name,
					ExactValue:   100 + i,
				}

				err = usRepo.Add(ctx, userSetting)
				require.NoError(t, err)

				userSetting.ExchangeID = exchangeID
				userSetting.PairID = pairID
				expectedSettings = append(expectedSettings, userSetting)
			}

			settings, err := usRepo.AllByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Len(t, settings, 3)

			for _, expected := range expectedSettings {
				found := false
				for _, setting := range settings {
					if setting.ExchangeID == expected.ExchangeID &&
						setting.PairID == expected.PairID &&
						setting.ExactValue == expected.ExactValue &&
						setting.ExchangeName == expected.ExchangeName &&
						setting.PairName == expected.PairName {
						found = true
						break
					}
				}
				assert.True(t, found, "Setting not found: %+v", expected)
			}
		})

		t.Run("get_settings_by_exchange_and_pair", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			exchange := CreateTestExchange(t)
			exchangeID, err := exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			pair := CreateTestPair(t)
			pairID, err := pairRepo.Add(ctx, pair.Name)
			require.NoError(t, err)

			userSetting := models.UserSettings{
				UserID:       userID,
				ExchangeName: exchange.Name,
				PairName:     pair.Name,
				ExactValue:   150,
			}

			err = usRepo.Add(ctx, userSetting)
			require.NoError(t, err)

			settings, err := usRepo.ByExchangeAndPair(ctx, exchangeID, pairID)
			require.NoError(t, err)
			assert.Len(t, settings, 1)
			assert.Equal(t, userSetting.ExactValue, settings[0].ExactValue)
		})

		t.Run("get_subscribed_pairs_by_exchange", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			exchange := CreateTestExchange(t)
			_, err = exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			var expectedPairNames []string
			for i := 0; i < 3; i++ {
				pair := CreateTestPair(t)
				_, err := pairRepo.Add(ctx, pair.Name)
				require.NoError(t, err)

				userSetting := models.UserSettings{
					UserID:       userID,
					ExchangeName: exchange.Name,
					PairName:     pair.Name,
					ExactValue:   100 + i,
				}

				err = usRepo.Add(ctx, userSetting)
				require.NoError(t, err)

				expectedPairNames = append(expectedPairNames, pair.Name)
			}

			pairNames, err := usRepo.SubscribedPairsByExchange(ctx, exchange.Name)
			require.NoError(t, err)
			assert.Len(t, pairNames, 3)

			for _, expectedName := range expectedPairNames {
				assert.Contains(t, pairNames, expectedName)
			}
		})
	})

	t.Run("Update", func(t *testing.T) {
		t.Run("successful_update", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			exchange := CreateTestExchange(t)
			_, err = exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			pair := CreateTestPair(t)
			_, err = pairRepo.Add(ctx, pair.Name)
			require.NoError(t, err)

			userSetting := models.UserSettings{
				UserID:       userID,
				ExchangeName: exchange.Name,
				PairName:     pair.Name,
				ExactValue:   100,
			}

			err = usRepo.Add(ctx, userSetting)
			require.NoError(t, err)

			// Update using the correct method signature
			err = usRepo.UpdateExactValue(ctx, userID, 200, exchange.Name, pair.Name)
			require.NoError(t, err)

			settings, err := usRepo.AllByUserID(ctx, userID)
			require.NoError(t, err)
			require.Len(t, settings, 1)
			assert.Equal(t, 200, settings[0].ExactValue)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("delete_successful", func(t *testing.T) {
			user := CreateTestUser(t)
			userID, err := userRepo.InsertUser(ctx, user)
			require.NoError(t, err)

			exchange := CreateTestExchange(t)
			_, err = exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			pair := CreateTestPair(t)
			_, err = pairRepo.Add(ctx, pair.Name)
			require.NoError(t, err)

			userSetting := models.UserSettings{
				UserID:       userID,
				ExchangeName: exchange.Name,
				PairName:     pair.Name,
				ExactValue:   100,
			}

			err = usRepo.Add(ctx, userSetting)
			require.NoError(t, err)

			err = usRepo.DeleteSetting(ctx, userID, pair.Name)
			require.NoError(t, err)

			settings, err := usRepo.AllByUserID(ctx, userID)
			require.NoError(t, err)
			assert.Empty(t, settings)
		})
	})
}
