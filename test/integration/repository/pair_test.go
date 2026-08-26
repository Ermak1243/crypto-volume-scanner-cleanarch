package repository

import (
	"context"
	"cvs/internal/models"
	"fmt"
	irepo "cvs/internal/repository"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPairRepository(t *testing.T) {
	db, cleanup := GetTestDB(t)
	defer cleanup()

	repo := irepo.NewPair(db)
	exchangeRepo := irepo.NewExchange(db)
	ctx := context.Background()

	t.Run("Add", func(t *testing.T) {
		t.Run("successful_add", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			pairID, err := repo.Add(ctx, pairName)
			require.NoError(t, err)
			assert.Greater(t, pairID, 0)
		})

		t.Run("duplicate_name", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			_, err := repo.Add(ctx, pairName)
			require.NoError(t, err)

			_, err = repo.Add(ctx, pairName)
			assert.Error(t, err)
		})
	})

	t.Run("AddBatch", func(t *testing.T) {
		t.Run("successful_batch_add", func(t *testing.T) {
			// Create exchange using repository
			exchange := CreateTestExchange(t)
			_, err := exchangeRepo.Add(ctx, exchange)
			require.NoError(t, err)

			pairNames := []string{
				fmt.Sprintf("test_pair1_%d", time.Now().UnixNano()),
				fmt.Sprintf("test_pair2_%d", time.Now().UnixNano()),
			}

			err = repo.AddBatch(ctx, exchange.Name, pairNames)
			require.NoError(t, err)

			// Verify pairs were added
			for _, name := range pairNames {
				_, err := repo.ByName(ctx, name)
				assert.NoError(t, err)
			}
		})
	})

	t.Run("Get", func(t *testing.T) {
		t.Run("get_by_id_existing", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			pairID, err := repo.Add(ctx, pairName)
			require.NoError(t, err)

			foundPair, err := repo.ByPairID(ctx, pairID)
			require.NoError(t, err)
			assert.Equal(t, pairID, foundPair.ID)
			assert.Equal(t, pairName, foundPair.Name)
		})

		t.Run("get_by_name_existing", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			pairID, err := repo.Add(ctx, pairName)
			require.NoError(t, err)

			foundPair, err := repo.ByName(ctx, pairName)
			require.NoError(t, err)
			assert.Equal(t, pairID, foundPair.ID)
			assert.Equal(t, pairName, foundPair.Name)
		})

		t.Run("get_all_pairs", func(t *testing.T) {
			var insertedPairs []models.Pair
			for i := 0; i < 3; i++ {
				pairName := fmt.Sprintf("test_pair_%d_%d", i, time.Now().UnixNano())
				pairID, err := repo.Add(ctx, pairName)
				require.NoError(t, err)
				insertedPairs = append(insertedPairs, models.Pair{
					ID:   pairID,
					Name: pairName,
				})
			}

			allPairs, err := repo.All(ctx)
			require.NoError(t, err)

			for _, insertedPair := range insertedPairs {
				found := false
				for _, pair := range allPairs {
					if pair.ID == insertedPair.ID && pair.Name == insertedPair.Name {
						found = true
						break
					}
				}
				assert.True(t, found, "Pair %v not found", insertedPair)
			}
		})
	})

	t.Run("Update", func(t *testing.T) {
		t.Run("successful_update", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			pairID, err := repo.Add(ctx, pairName)
			require.NoError(t, err)

			updatedName := fmt.Sprintf("test_updated_%d", time.Now().UnixNano())
			pair := models.Pair{
				ID:   pairID,
				Name: updatedName,
			}

			err = repo.UpdatePair(ctx, pair)
			require.NoError(t, err)

			updatedPair, err := repo.ByPairID(ctx, pairID)
			require.NoError(t, err)
			assert.Equal(t, updatedName, updatedPair.Name)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("delete_successful", func(t *testing.T) {
			pairName := fmt.Sprintf("test_pair_%d", time.Now().UnixNano())
			pairID, err := repo.Add(ctx, pairName)
			require.NoError(t, err)

			err = repo.DeletePair(ctx, pairID)
			require.NoError(t, err)

			_, err = repo.ByPairID(ctx, pairID)
			assert.Error(t, err)
		})
	})
}
