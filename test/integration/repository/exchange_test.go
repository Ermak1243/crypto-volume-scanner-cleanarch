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

func TestExchangeRepository(t *testing.T) {
	db, cleanup := GetTestDB(t)
	defer cleanup()

	repo := irepo.NewExchange(db)
	ctx := context.Background()

	t.Run("Add", func(t *testing.T) {
		t.Run("successful_add", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			exchangeID, err := repo.Add(ctx, exchange)
			require.NoError(t, err)
			assert.Greater(t, exchangeID, 0)
		})

		t.Run("duplicate_name", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			id1, err := repo.Add(ctx, exchange)
			require.NoError(t, err)

			id2, err := repo.Add(ctx, exchange)
			require.NoError(t, err)
			assert.Equal(t, id1, id2)
		})
	})

	t.Run("Get", func(t *testing.T) {
		t.Run("get_by_id_existing", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			exchangeID, err := repo.Add(ctx, exchange)
			require.NoError(t, err)

			foundExchange, err := repo.ByExchangeID(ctx, exchangeID)
			require.NoError(t, err)
			assert.Equal(t, exchangeID, foundExchange.ID)
			assert.Equal(t, exchange.Name, foundExchange.Name)
		})

		t.Run("get_by_name_existing", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			exchangeID, err := repo.Add(ctx, exchange)
			require.NoError(t, err)

			foundExchange, err := repo.ByName(ctx, exchange.Name)
			require.NoError(t, err)
			assert.Equal(t, exchangeID, foundExchange.ID)
			assert.Equal(t, exchange.Name, foundExchange.Name)
		})

		t.Run("get_all_exchanges", func(t *testing.T) {
			var insertedExchanges []models.Exchange
			for i := 0; i < 3; i++ {
				exchange := CreateTestExchange(t)
				exchangeID, err := repo.Add(ctx, exchange)
				require.NoError(t, err)
				exchange.ID = exchangeID
				insertedExchanges = append(insertedExchanges, exchange)
			}

			allExchanges, err := repo.All(ctx)
			require.NoError(t, err)

			for _, insertedExchange := range insertedExchanges {
				found := false
				for _, exchange := range allExchanges {
					if exchange.ID == insertedExchange.ID && exchange.Name == insertedExchange.Name {
						found = true
						break
					}
				}
				assert.True(t, found, "Exchange %v not found", insertedExchange)
			}
		})
	})

	t.Run("Update", func(t *testing.T) {
		t.Run("successful_update", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			exchangeID, err := repo.Add(ctx, exchange)
			require.NoError(t, err)

			exchange.ID = exchangeID
			exchange.Name = fmt.Sprintf("test_updated_%d", time.Now().UnixNano())

			err = repo.UpdateExchange(ctx, exchange)
			require.NoError(t, err)

			updatedExchange, err := repo.ByExchangeID(ctx, exchangeID)
			require.NoError(t, err)
			assert.Equal(t, exchange.Name, updatedExchange.Name)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("delete_successful", func(t *testing.T) {
			exchange := CreateTestExchange(t)
			exchangeID, err := repo.Add(ctx, exchange)
			require.NoError(t, err)

			err = repo.DeleteExchange(ctx, exchangeID)
			require.NoError(t, err)

			_, err = repo.ByExchangeID(ctx, exchangeID)
			assert.Error(t, err)
		})
	})
}
