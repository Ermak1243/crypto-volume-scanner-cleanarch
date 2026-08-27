package orderbook

import (
	"cvs/internal/models"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOrderbook(t *testing.T) {
	t.Parallel()

	ob := NewOrderbook()
	assert.NotNil(t, ob)
}

func TestAsks(t *testing.T) {
	t.Parallel()

	t.Run("empty pair", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		_, err := ob.Asks("")
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("pair not found", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		_, err := ob.Asks("BTC_USDT")
		assert.Equal(t, ErrPairNotFound, err)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
			{101.0, 2.0},
		}, [][]interface{}{})
		assert.NoError(t, err)

		asks, err := ob.Asks("BTC_USDT")
		assert.NoError(t, err)
		assert.Len(t, asks, 2)
		assert.Equal(t, 1.0, asks["100"])
		assert.Equal(t, 2.0, asks["101"])
	})
}

func TestBids(t *testing.T) {
	t.Parallel()

	t.Run("empty pair", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		_, err := ob.Bids("")
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("pair not found", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		_, err := ob.Bids("BTC_USDT")
		assert.Equal(t, ErrPairNotFound, err)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{}, [][]interface{}{
			{99.0, 1.5},
			{98.0, 2.5},
		})
		assert.NoError(t, err)

		bids, err := ob.Bids("BTC_USDT")
		assert.NoError(t, err)
		assert.Len(t, bids, 2)
		assert.Equal(t, 1.5, bids["99"])
		assert.Equal(t, 2.5, bids["98"])
	})
}

func TestUpsert(t *testing.T) {
	t.Parallel()

	t.Run("empty pair", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("", [][]interface{}{}, [][]interface{}{})
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("empty data", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{}, [][]interface{}{})
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("invalid ask price", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{"invalid", 1.0},
		}, [][]interface{}{})
		assert.ErrorContains(t, err, "invalid asks data")
		assert.ErrorContains(t, err, "invalid price")
	})

	t.Run("invalid ask volume", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, "invalid"},
		}, [][]interface{}{})
		assert.ErrorContains(t, err, "invalid asks data")
		assert.ErrorContains(t, err, "invalid volume")
	})

	t.Run("invalid bid price", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{}, [][]interface{}{
			{"invalid", 1.5},
		})
		assert.ErrorContains(t, err, "invalid bids data")
		assert.ErrorContains(t, err, "invalid price")
	})

	t.Run("invalid bid volume", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{}, [][]interface{}{
			{99.0, "invalid"},
		})
		assert.ErrorContains(t, err, "invalid bids data")
		assert.ErrorContains(t, err, "invalid volume")
	})

	t.Run("success with asks only", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
			{101.0, 2.0},
		}, [][]interface{}{})
		assert.NoError(t, err)
		assert.True(t, ob.HasPair("BTC_USDT"))
	})

	t.Run("success with bids only", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{}, [][]interface{}{
			{99.0, 1.5},
			{98.0, 2.5},
		})
		assert.NoError(t, err)
		assert.True(t, ob.HasPair("BTC_USDT"))
	})

	t.Run("success with both asks and bids", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
			{101.0, 2.0},
		}, [][]interface{}{
			{99.0, 1.5},
			{98.0, 2.5},
		})
		assert.NoError(t, err)
		assert.True(t, ob.HasPair("BTC_USDT"))
	})

	t.Run("update existing pair", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
		}, [][]interface{}{})
		assert.NoError(t, err)

		err = ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 3.0},
			{102.0, 4.0},
		}, [][]interface{}{})
		assert.NoError(t, err)

		asks, err := ob.Asks("BTC_USDT")
		assert.NoError(t, err)
		assert.Len(t, asks, 2)
		assert.Equal(t, 3.0, asks["100"])
		assert.Equal(t, 4.0, asks["102"])
	})
}

func TestSearchVolume(t *testing.T) {
	t.Parallel()

	setupOrderbook := func() *Orderbook {
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
			{101.0, 2.0},
			{102.0, 3.0},
		}, [][]interface{}{
			{99.0, 1.5},
			{98.0, 2.5},
			{97.0, 3.5},
		})
		if err != nil {
			t.Fatal(err)
		}
		return ob
	}

	t.Run("empty pair", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		_, err := ob.SearchVolume("", "binance", 2.0)
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("empty exchange", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		_, err := ob.SearchVolume("BTC_USDT", "", 2.0)
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("invalid search value", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		_, err := ob.SearchVolume("BTC_USDT", "binance", 0)
		assert.Equal(t, ErrInvalidInput, err)
	})

	t.Run("pair not found", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		_, err := ob.SearchVolume("ETH_USDT", "binance", 2.0)
		assert.Equal(t, ErrPairNotFound, err)
	})

	t.Run("search in asks", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		result, err := ob.SearchVolume("BTC_USDT", "binance", 2.0)
		assert.NoError(t, err)
		assert.Len(t, result, 2)

		var askResult models.FoundVolume
		for _, r := range result {
			if r.Side == "asks" {
				askResult = r
				break
			}
		}

		assert.Equal(t, "asks", askResult.Side)
		assert.Equal(t, "BTC_USDT", askResult.Pair)
		assert.Equal(t, "binance", askResult.Exchange)
		assert.Equal(t, 2.0, askResult.Volume)
		assert.Equal(t, 101.0, askResult.Price)
		assert.InDelta(t, 1.0, askResult.Difference, 0.01)
	})

	t.Run("search in bids", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		result, err := ob.SearchVolume("BTC_USDT", "binance", 2.5)
		assert.NoError(t, err)
		assert.Len(t, result, 2)

		var bidResult models.FoundVolume
		for _, r := range result {
			if r.Side == "bids" {
				bidResult = r
				break
			}
		}
		require.NotEmpty(t, bidResult.Side, "bids result should be found")
		assert.Equal(t, "bids", bidResult.Side)
		assert.Equal(t, "BTC_USDT", bidResult.Pair)
		assert.Equal(t, "binance", bidResult.Exchange)
		assert.Equal(t, 2.5, bidResult.Volume)
		assert.Equal(t, 98.0, bidResult.Price)
		assert.InDelta(t, 1.02, bidResult.Difference, 0.01)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		ob := setupOrderbook()
		_, err := ob.SearchVolume("BTC_USDT", "binance", 200.0)
		assert.Equal(t, ErrSearchNotFound, err)
	})
}

func TestGetPairs(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		pairs := ob.Pairs()
		assert.Empty(t, pairs)
	})

	t.Run("with data", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
		}, [][]interface{}{})
		assert.NoError(t, err)

		err = ob.Upsert("ETH_USDT", [][]interface{}{
			{2000.0, 1.0},
		}, [][]interface{}{})
		assert.NoError(t, err)

		pairs := ob.Pairs()
		assert.Len(t, pairs, 2)
		assert.Contains(t, pairs, "BTC_USDT")
		assert.Contains(t, pairs, "ETH_USDT")
	})
}

func TestClear(t *testing.T) {
	t.Parallel()

	ob := NewOrderbook()
	err := ob.Upsert("BTC_USDT", [][]interface{}{
		{100.0, 1.0},
	}, [][]interface{}{})
	assert.NoError(t, err)

	assert.True(t, ob.HasPair("BTC_USDT"))

	ob.Clear()
	assert.False(t, ob.HasPair("BTC_USDT"))
	assert.Empty(t, ob.Pairs())
}

func TestHasPair(t *testing.T) {
	t.Parallel()

	t.Run("not exists", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		assert.False(t, ob.HasPair("BTC_USDT"))
	})

	t.Run("exists", func(t *testing.T) {
		t.Parallel()
		ob := NewOrderbook()
		err := ob.Upsert("BTC_USDT", [][]interface{}{
			{100.0, 1.0},
		}, [][]interface{}{})
		assert.NoError(t, err)
		assert.True(t, ob.HasPair("BTC_USDT"))
	})
}

func generateOrders(n int) [][]interface{} {
	orders := make([][]interface{}, n)
	for i := 0; i < n; i++ {
		price := float64(100000 + i)
		volume := float64(i+1) * 0.1
		orders[i] = []interface{}{price, volume}
	}
	return orders
}

func BenchmarkUpsert(b *testing.B) {
	for _, size := range []int{50, 200, 500} {
		b.Run(fmt.Sprintf("levels=%d", size), func(b *testing.B) {
			asks := generateOrders(size)
			bids := generateOrders(size)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ob := NewOrderbook()
				_ = ob.Upsert("BTC_USDT", asks, bids)
			}
		})
	}
}

func BenchmarkUpsertReuse(b *testing.B) {
	for _, size := range []int{50, 200, 500} {
		b.Run(fmt.Sprintf("levels=%d", size), func(b *testing.B) {
			asks := generateOrders(size)
			bids := generateOrders(size)
			ob := NewOrderbook()
			_ = ob.Upsert("BTC_USDT", asks, bids)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = ob.Upsert("BTC_USDT", asks, bids)
			}
		})
	}
}

func BenchmarkSearchVolume(b *testing.B) {
	for _, size := range []int{50, 200, 500} {
		b.Run(fmt.Sprintf("levels=%d", size), func(b *testing.B) {
			ob := NewOrderbook()
			asks := generateOrders(size)
			bids := generateOrders(size)
			_ = ob.Upsert("BTC_USDT", asks, bids)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, _ = ob.SearchVolume("BTC_USDT", "binance", float64(size/2))
			}
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	t.Parallel()

	ob := NewOrderbook()
	pair := "BTC_USDT"

	go func() {
		err := ob.Upsert(pair, [][]interface{}{
			{100.0, 1.0},
			{101.0, 2.0},
		}, [][]interface{}{
			{99.0, 1.5},
		})
		assert.NoError(t, err)
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		asks, err := ob.Asks(pair)
		if err == nil {
			assert.Len(t, asks, 2)
		}
	}()

	go func() {
		time.Sleep(20 * time.Millisecond)
		bids, err := ob.Bids(pair)
		if err == nil {
			assert.Len(t, bids, 1)
		}
	}()

	go func() {
		time.Sleep(30 * time.Millisecond)
		ob.Clear()
	}()

	time.Sleep(100 * time.Millisecond)
}
