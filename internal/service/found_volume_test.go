package service

import (
	"cvs/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFoundVolumesService(t *testing.T) {
	t.Parallel()

	svc := NewFoundVolume()
	assert.NotNil(t, svc)
}

func TestFoundVolumesService_UpsertFoundVolume(t *testing.T) {
	t.Parallel()

	t.Run("Insert new volume for new user", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{
			UserID: 1,
		}

		foundVolume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		// Insert new volume
		svc.UpsertFoundVolume(userData, foundVolume)

		// Verify insertion
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, foundVolume, volumes[0])
	})

	t.Run("Insert multiple volumes for same user", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{
			UserID: 1,
		}

		volume1 := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		volume2 := models.FoundVolume{
			Pair:     "ETH/USD",
			Exchange: "coinbase",
			Side:     "bids",
			Price:    3000.0,
		}

		// Insert volumes
		svc.UpsertFoundVolume(userData, volume1)
		svc.UpsertFoundVolume(userData, volume2)

		// Verify both volumes exist
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 2)

		// Check that both volumes are present
		volumeMap := make(map[string]models.FoundVolume)
		for _, v := range volumes {
			key := v.Pair + v.Exchange + v.Side
			volumeMap[key] = v
		}

		assert.Equal(t, volume1, volumeMap["BTC/USDbinanceasks"])
		assert.Equal(t, volume2, volumeMap["ETH/USDcoinbasebids"])
	})

	t.Run("Update existing volume", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{
			UserID: 1,
		}

		originalVolume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		updatedVolume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    55000.0,
		}

		// Insert original volume
		svc.UpsertFoundVolume(userData, originalVolume)

		// Update volume
		svc.UpsertFoundVolume(userData, updatedVolume)

		// Verify update
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, updatedVolume, volumes[0])
	})

	t.Run("Remove volume when price is zero", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{
			UserID: 1,
		}

		// Insert volume first
		volume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}
		svc.UpsertFoundVolume(userData, volume)

		// Verify insertion
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)

		// Set price to zero to remove
		volume.Price = 0
		svc.UpsertFoundVolume(userData, volume)

		// Verify removal
		volumes, err = svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 0)
	})

	t.Run("Different users have separate data", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData1 := models.UserSettings{UserID: 1}
		userData2 := models.UserSettings{UserID: 2}

		volume1 := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		volume2 := models.FoundVolume{
			Pair:     "ETH/USD",
			Exchange: "coinbase",
			Side:     "bids",
			Price:    3000.0,
		}

		// Insert volumes for different users
		svc.UpsertFoundVolume(userData1, volume1)
		svc.UpsertFoundVolume(userData2, volume2)

		// Verify user 1 has only volume1
		volumes1, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes1, 1)
		assert.Equal(t, volume1, volumes1[0])

		// Verify user 2 has only volume2
		volumes2, err := svc.All(2)
		require.NoError(t, err)
		assert.Len(t, volumes2, 1)
		assert.Equal(t, volume2, volumes2[0])
	})
}

func TestFoundVolumesService_DeleteFoundVolume(t *testing.T) {
	t.Parallel()

	t.Run("Delete existing volumes", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		// Insert asks and bids volumes
		asksVolume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		bidsVolume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "bids",
			Price:    49000.0,
		}

		svc.UpsertFoundVolume(userData, asksVolume)
		svc.UpsertFoundVolume(userData, bidsVolume)

		// Verify both volumes exist
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 2)

		// Delete volumes
		svc.DeleteFoundVolume(1, "BTC/USD", "binance")

		// Verify volumes are deleted
		volumes, err = svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 0)
	})

	t.Run("Delete specific pair while keeping others", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		// Insert volumes for different pairs
		btcAsks := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		btcBids := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "bids",
			Price:    49000.0,
		}

		ethAsks := models.FoundVolume{
			Pair:     "ETH/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    3000.0,
		}

		svc.UpsertFoundVolume(userData, btcAsks)
		svc.UpsertFoundVolume(userData, btcBids)
		svc.UpsertFoundVolume(userData, ethAsks)

		// Verify all volumes exist
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 3)

		// Delete only BTC/USD volumes
		svc.DeleteFoundVolume(1, "BTC/USD", "binance")

		// Verify only ETH/USD remains
		volumes, err = svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, ethAsks, volumes[0])
	})
}

func TestFoundVolumesService_All(t *testing.T) {
	t.Parallel()

	t.Run("Get volumes for existing user", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		volume1 := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		volume2 := models.FoundVolume{
			Pair:     "ETH/USD",
			Exchange: "coinbase",
			Side:     "bids",
			Price:    3000.0,
		}

		svc.UpsertFoundVolume(userData, volume1)
		svc.UpsertFoundVolume(userData, volume2)

		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 2)

		// Verify both volumes are present (order may vary)
		volumeMap := make(map[string]models.FoundVolume)
		for _, v := range volumes {
			key := v.Pair + v.Exchange + v.Side
			volumeMap[key] = v
		}

		assert.Equal(t, volume1, volumeMap["BTC/USDbinanceasks"])
		assert.Equal(t, volume2, volumeMap["ETH/USDcoinbasebids"])
	})

	t.Run("Get volumes for non-existing user", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		volumes, err := svc.All(999)
		require.NoError(t, err)
		assert.Len(t, volumes, 0)
	})

	t.Run("Get empty volumes for user with no data", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 0)
	})
}

func TestFoundVolumesService_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	t.Run("Concurrent upsert operations", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		// Run concurrent upsert operations
		done := make(chan bool)

		for i := 0; i < 10; i++ {
			go func(index int) {
				defer func() { done <- true }()

				volume := models.FoundVolume{
					Pair:     "BTC/USD",
					Exchange: "binance",
					Side:     "asks",
					Price:    float64(50000 + index),
				}

				svc.UpsertFoundVolume(userData, volume)
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < 10; i++ {
			<-done
		}

		// Verify that only one volume exists (last update wins)
		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, "BTC/USD", volumes[0].Pair)
		assert.Equal(t, "binance", volumes[0].Exchange)
		assert.Equal(t, "asks", volumes[0].Side)
		// Price should be one of the values from 50000 to 50009
		assert.GreaterOrEqual(t, volumes[0].Price, 50000.0)
		assert.LessOrEqual(t, volumes[0].Price, 50009.0)
	})
}

func TestFoundVolumesService_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("Empty pair name", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		volume := models.FoundVolume{
			Pair:     "",
			Exchange: "binance",
			Side:     "asks",
			Price:    50000.0,
		}

		svc.UpsertFoundVolume(userData, volume)

		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, "", volumes[0].Pair)
	})

	t.Run("Empty exchange name", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		volume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "",
			Side:     "asks",
			Price:    50000.0,
		}

		svc.UpsertFoundVolume(userData, volume)

		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, "", volumes[0].Exchange)
	})

	t.Run("Negative price", func(t *testing.T) {
		t.Parallel()

		svc := NewFoundVolume()

		userData := models.UserSettings{UserID: 1}

		volume := models.FoundVolume{
			Pair:     "BTC/USD",
			Exchange: "binance",
			Side:     "asks",
			Price:    -1000.0,
		}

		svc.UpsertFoundVolume(userData, volume)

		volumes, err := svc.All(1)
		require.NoError(t, err)
		assert.Len(t, volumes, 1)
		assert.Equal(t, -1000.0, volumes[0].Price)
	})
}
