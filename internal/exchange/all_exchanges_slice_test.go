package exchange_test

import (
	"cvs/internal/exchange"
	exchangemocks "cvs/internal/exchange/mocks"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAllExchanges(t *testing.T) {
	t.Parallel()

	t.Run("Creates valid service", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()
		assert.NotNil(t, service)
	})
}

func TestAllExchanges_Add(t *testing.T) {
	t.Parallel()

	t.Run("Add valid exchange successfully", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange := exchangemocks.NewMockExchange(t)
		mockExchange.On("ExchangeName").Return("test_exchange")

		err := service.Add(mockExchange)
		assert.NoError(t, err)

		retrievedExchange := service.Get("test_exchange")
		assert.Equal(t, mockExchange, retrievedExchange)

		mockExchange.AssertExpectations(t)
	})

	t.Run("Add nil exchange returns error", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		err := service.Add(nil)
		assert.Error(t, err)
		assert.Equal(t, 0, service.Count())
	})

	t.Run("Add exchange with empty name returns error", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange := exchangemocks.NewMockExchange(t)
		mockExchange.On("ExchangeName").Return("")

		err := service.Add(mockExchange)
		assert.Error(t, err)
		assert.Equal(t, 0, service.Count())

		mockExchange.AssertExpectations(t)
	})

	t.Run("Add multiple exchanges", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("exchange1")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("exchange2")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))

		assert.Equal(t, 2, service.Count())
		assert.Equal(t, mockExchange1, service.Get("exchange1"))
		assert.Equal(t, mockExchange2, service.Get("exchange2"))

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
	})

	t.Run("Add exchange with duplicate name overwrites", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("duplicate_name")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("duplicate_name")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))

		assert.Equal(t, 1, service.Count())
		assert.Equal(t, mockExchange2, service.Get("duplicate_name"))

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
	})
}

func TestAllExchanges_Get(t *testing.T) {
	t.Parallel()

	t.Run("Get existing exchange", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange := exchangemocks.NewMockExchange(t)
		mockExchange.On("ExchangeName").Return("test_exchange")

		assert.NoError(t, service.Add(mockExchange))

		retrievedExchange := service.Get("test_exchange")
		assert.Equal(t, mockExchange, retrievedExchange)

		mockExchange.AssertExpectations(t)
	})

	t.Run("Get non-existent exchange returns nil", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		retrievedExchange := service.Get("non_existent")
		assert.Nil(t, retrievedExchange)
	})

	t.Run("Get with empty name returns nil", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		retrievedExchange := service.Get("")
		assert.Nil(t, retrievedExchange)
	})
}

func TestAllExchanges_All(t *testing.T) {
	t.Parallel()

	t.Run("All returns empty slice when no exchanges", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		exchanges := service.All()
		assert.Empty(t, exchanges)
	})

	t.Run("All returns all added exchanges", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("exchange1")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("exchange2")
		mockExchange3 := exchangemocks.NewMockExchange(t)
		mockExchange3.On("ExchangeName").Return("exchange3")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))
		assert.NoError(t, service.Add(mockExchange3))

		exchanges := service.All()
		assert.Len(t, exchanges, 3)

		exchangeSet := make(map[exchange.Exchange]bool)
		for _, ex := range exchanges {
			exchangeSet[ex] = true
		}

		assert.True(t, exchangeSet[mockExchange1])
		assert.True(t, exchangeSet[mockExchange2])
		assert.True(t, exchangeSet[mockExchange3])

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
		mockExchange3.AssertExpectations(t)
	})
}

func TestAllExchanges_ByNames(t *testing.T) {
	t.Parallel()

	t.Run("GetByNames returns empty slice when no exchanges exist", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		exchanges := service.ByNames([]string{"exchange1", "exchange2"})
		assert.Empty(t, exchanges)
	})

	t.Run("GetByNames returns empty slice for empty input", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		exchanges := service.ByNames([]string{})
		assert.Empty(t, exchanges)
	})

	t.Run("GetByNames returns existing exchanges", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("exchange1")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("exchange2")
		mockExchange3 := exchangemocks.NewMockExchange(t)
		mockExchange3.On("ExchangeName").Return("exchange3")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))
		assert.NoError(t, service.Add(mockExchange3))

		exchanges := service.ByNames([]string{"exchange1", "exchange3"})
		assert.Len(t, exchanges, 2)

		exchangeSet := make(map[exchange.Exchange]bool)
		for _, ex := range exchanges {
			exchangeSet[ex] = true
		}

		assert.True(t, exchangeSet[mockExchange1])
		assert.True(t, exchangeSet[mockExchange3])
		assert.False(t, exchangeSet[mockExchange2])

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
		mockExchange3.AssertExpectations(t)
	})

	t.Run("GetByNames skips non-existent exchanges", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange := exchangemocks.NewMockExchange(t)
		mockExchange.On("ExchangeName").Return("existing_exchange")

		assert.NoError(t, service.Add(mockExchange))

		exchanges := service.ByNames([]string{"existing_exchange", "non_existent"})
		assert.Len(t, exchanges, 1)
		assert.Equal(t, mockExchange, exchanges[0])

		mockExchange.AssertExpectations(t)
	})
}

func TestAllExchanges_Count(t *testing.T) {
	t.Parallel()

	t.Run("Count returns 0 for empty service", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		count := service.Count()
		assert.Equal(t, 0, count)
	})

	t.Run("Count increases as exchanges are added", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		assert.Equal(t, 0, service.Count())

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("exchange1")

		assert.NoError(t, service.Add(mockExchange1))
		assert.Equal(t, 1, service.Count())

		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("exchange2")

		assert.NoError(t, service.Add(mockExchange2))
		assert.Equal(t, 2, service.Count())

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
	})

	t.Run("Count doesn't increase for duplicate names", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("duplicate_name")

		assert.NoError(t, service.Add(mockExchange1))
		assert.Equal(t, 1, service.Count())

		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("duplicate_name")

		assert.NoError(t, service.Add(mockExchange2))
		assert.Equal(t, 1, service.Count())

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
	})
}

func TestAllExchanges_Remove(t *testing.T) {
	t.Parallel()

	t.Run("Remove existing exchange successfully", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange := exchangemocks.NewMockExchange(t)
		mockExchange.On("ExchangeName").Return("test_exchange")

		assert.NoError(t, service.Add(mockExchange))
		assert.Equal(t, 1, service.Count())

		removed := service.Remove("test_exchange")
		assert.True(t, removed)
		assert.Equal(t, 0, service.Count())

		retrievedExchange := service.Get("test_exchange")
		assert.Nil(t, retrievedExchange)

		mockExchange.AssertExpectations(t)
	})

	t.Run("Remove non-existent exchange returns false", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		removed := service.Remove("non_existent")
		assert.False(t, removed)
	})

	t.Run("Remove with empty name returns false", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		removed := service.Remove("")
		assert.False(t, removed)
	})

	t.Run("Remove one exchange leaves others intact", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("exchange1")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("exchange2")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))
		assert.Equal(t, 2, service.Count())

		removed := service.Remove("exchange1")
		assert.True(t, removed)
		assert.Equal(t, 1, service.Count())

		assert.Nil(t, service.Get("exchange1"))
		assert.Equal(t, mockExchange2, service.Get("exchange2"))

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
	})
}

func TestAllExchanges_IntegrationScenarios(t *testing.T) {
	t.Parallel()

	t.Run("Complex workflow with multiple operations", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		mockExchange1 := exchangemocks.NewMockExchange(t)
		mockExchange1.On("ExchangeName").Return("binance_spot")
		mockExchange2 := exchangemocks.NewMockExchange(t)
		mockExchange2.On("ExchangeName").Return("bybit_futures")
		mockExchange3 := exchangemocks.NewMockExchange(t)
		mockExchange3.On("ExchangeName").Return("binance_futures")

		assert.NoError(t, service.Add(mockExchange1))
		assert.NoError(t, service.Add(mockExchange2))
		assert.NoError(t, service.Add(mockExchange3))

		assert.Equal(t, 3, service.Count())
		assert.Equal(t, mockExchange1, service.Get("binance_spot"))
		assert.Equal(t, mockExchange2, service.Get("bybit_futures"))
		assert.Equal(t, mockExchange3, service.Get("binance_futures"))

		selected := service.ByNames([]string{"binance_spot", "binance_futures"})
		assert.Len(t, selected, 2)

		all := service.All()
		assert.Len(t, all, 3)

		removed := service.Remove("bybit_futures")
		assert.True(t, removed)
		assert.Equal(t, 2, service.Count())

		assert.Nil(t, service.Get("bybit_futures"))
		assert.Equal(t, mockExchange1, service.Get("binance_spot"))
		assert.Equal(t, mockExchange3, service.Get("binance_futures"))

		mockExchange1.AssertExpectations(t)
		mockExchange2.AssertExpectations(t)
		mockExchange3.AssertExpectations(t)
	})

	t.Run("Edge cases and error conditions", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		err := service.Add(nil)
		assert.Error(t, err)

		result := service.Get("")
		assert.Nil(t, result)

		removed := service.Remove("")
		assert.False(t, removed)

		assert.Equal(t, 0, service.Count())
		assert.Empty(t, service.All())
	})

	t.Run("Thread safety simulation", func(t *testing.T) {
		t.Parallel()

		service := exchange.NewAllExchanges()

		exchanges := make([]*exchangemocks.MockExchange, 10)
		for i := 0; i < 10; i++ {
			exchanges[i] = exchangemocks.NewMockExchange(t)
			exchangeName := fmt.Sprintf("exchange_%d", i)
			exchanges[i].On("ExchangeName").Return(exchangeName)
		}

		for _, ex := range exchanges {
			assert.NoError(t, service.Add(ex))
		}

		assert.Equal(t, 10, service.Count())
		all := service.All()
		assert.Len(t, all, 10)

		for i := 0; i < 10; i++ {
			exchangeName := fmt.Sprintf("exchange_%d", i)
			retrievedExchange := service.Get(exchangeName)
			assert.NotNil(t, retrievedExchange)
			assert.Equal(t, exchanges[i], retrievedExchange)
		}

		for _, ex := range exchanges {
			ex.AssertExpectations(t)
		}
	})
}
