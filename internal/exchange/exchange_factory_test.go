package exchange_test

import (
	"testing"
	"time"

	"cvs/internal/exchange"
	"cvs/internal/exchange/binance"
	"cvs/internal/exchange/bybit"
	exchangemocks "cvs/internal/exchange/mocks"
	"cvs/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestExchangeFactory_CreateExchange(t *testing.T) {
	t.Parallel()

	mockUserService := exchange.NewMockuserIDLister(t)
	mockUserSettingsService := exchange.NewMockuserSettingsLister(t)
	mockHTTPRequestService := exchange.NewMockhttpClient(t)
	mockFoundVolumesService := exchange.NewMockfoundVolumeWriter(t)
	mockExchangeService := exchange.NewMockexchangeRegistrar(t)
	mockPairService := exchange.NewMockpairBatchAdder(t)

	factory := exchange.NewExchangeFactory(
		mockUserService,
		mockUserSettingsService,
		mockHTTPRequestService,
		mockFoundVolumesService,
		mockExchangeService,
		mockPairService,
		exchange.OrderbookFactory(func() exchange.OrderbookService {
			return exchange.NewMockOrderbookService(t)
		}),
		nil,
	)

	testConfig := exchange.ExchangeConfig{
		Name:                "test_exchange",
		PairsURL:            "https://api.test.com/pairs",
		OrderbookURL:        "https://api.test.com/orderbook?symbol=",
		TimeBetweenRequests: 2 * time.Second,
		URLFormatter: func(url, pair string) string {
			return url + pair
		},
		OrderbookParser: func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
			return [][]interface{}{{"100", "1"}}, [][]interface{}{{"99", "1"}}, nil
		},
		ExchangePairsParser: func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
			return []models.ExchangePairs{}, nil
		},
	}

	result := factory.CreateExchange(testConfig)

	assert.NotNil(t, result)
	assert.Equal(t, "test_exchange", result.ExchangeName())
}

func TestExchangeFactory_CreateAllExchanges(t *testing.T) {
	t.Parallel()

	mockUserService := exchange.NewMockuserIDLister(t)
	mockUserSettingsService := exchange.NewMockuserSettingsLister(t)
	mockHTTPRequestService := exchange.NewMockhttpClient(t)
	mockFoundVolumesService := exchange.NewMockfoundVolumeWriter(t)

	mockConfigProvider := exchangemocks.NewMockExchangeConfigs(t)

	configs := []exchange.ExchangeConfig{
		{
			Name:                "exchange1",
			PairsURL:            "https://api1.com/pairs",
			OrderbookURL:        "https://api1.com/orderbook",
			TimeBetweenRequests: 1 * time.Second,
			URLFormatter: func(url, pair string) string {
				return url + pair
			},
			OrderbookParser: func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
				return [][]interface{}{}, [][]interface{}{}, nil
			},
			ExchangePairsParser: func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
				return []models.ExchangePairs{}, nil
			},
		},
		{
			Name:                "exchange2",
			PairsURL:            "https://api2.com/pairs",
			OrderbookURL:        "https://api2.com/orderbook",
			TimeBetweenRequests: 2 * time.Second,
			URLFormatter: func(url, pair string) string {
				return url + pair
			},
			OrderbookParser: func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
				return [][]interface{}{}, [][]interface{}{}, nil
			},
			ExchangePairsParser: func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
				return []models.ExchangePairs{}, nil
			},
		},
	}

	mockConfigProvider.On("Configs").Return(configs)

	mockExchangeService := exchange.NewMockexchangeRegistrar(t)
	mockPairService := exchange.NewMockpairBatchAdder(t)

	factory := exchange.NewExchangeFactory(
		mockUserService,
		mockUserSettingsService,
		mockHTTPRequestService,
		mockFoundVolumesService,
		mockExchangeService,
		mockPairService,
		exchange.OrderbookFactory(func() exchange.OrderbookService {
			return exchange.NewMockOrderbookService(t)
		}),
		nil,
	)

	exchanges := factory.CreateAllExchanges(mockConfigProvider)

	assert.Len(t, exchanges, 2)
	assert.Equal(t, "exchange1", exchanges[0].ExchangeName())
	assert.Equal(t, "exchange2", exchanges[1].ExchangeName())

	mockConfigProvider.AssertExpectations(t)
}

func TestExchangeFactory_CreateExchangeWithRealProviders(t *testing.T) {
	t.Parallel()

	mockUserService := exchange.NewMockuserIDLister(t)
	mockUserSettingsService := exchange.NewMockuserSettingsLister(t)
	mockHTTPRequestService := exchange.NewMockhttpClient(t)
	mockFoundVolumesService := exchange.NewMockfoundVolumeWriter(t)
	mockExchangeService := exchange.NewMockexchangeRegistrar(t)
	mockPairService := exchange.NewMockpairBatchAdder(t)

	factory := exchange.NewExchangeFactory(
		mockUserService,
		mockUserSettingsService,
		mockHTTPRequestService,
		mockFoundVolumesService,
		mockExchangeService,
		mockPairService,
		exchange.OrderbookFactory(func() exchange.OrderbookService {
			return exchange.NewMockOrderbookService(t)
		}),
		nil,
	)

	bybitProvider := bybit.New()
	binanceProvider := binance.New()

	t.Run("CreateExchange with Bybit config", func(t *testing.T) {
		config, found := bybitProvider.ConfigByName("bybit_spot")
		assert.True(t, found)

		result := factory.CreateExchange(config)
		assert.NotNil(t, result)
		assert.Equal(t, "bybit_spot", result.ExchangeName())
	})

	t.Run("CreateExchange with Binance config", func(t *testing.T) {
		config, found := binanceProvider.ConfigByName("binance_spot")
		assert.True(t, found)

		result := factory.CreateExchange(config)
		assert.NotNil(t, result)
		assert.Equal(t, "binance_spot", result.ExchangeName())
	})
}

func TestExchangeFactory_CreateAllExchangesWithCompositeConfigs(t *testing.T) {
	t.Parallel()

	mockUserService := exchange.NewMockuserIDLister(t)
	mockUserSettingsService := exchange.NewMockuserSettingsLister(t)
	mockHTTPRequestService := exchange.NewMockhttpClient(t)
	mockFoundVolumesService := exchange.NewMockfoundVolumeWriter(t)

	compositeProvider := exchange.NewCompositeConfigs(
		binance.New(),
		bybit.New(),
	)

	mockExchangeService := exchange.NewMockexchangeRegistrar(t)
	mockPairService := exchange.NewMockpairBatchAdder(t)

	factory := exchange.NewExchangeFactory(
		mockUserService,
		mockUserSettingsService,
		mockHTTPRequestService,
		mockFoundVolumesService,
		mockExchangeService,
		mockPairService,
		exchange.OrderbookFactory(func() exchange.OrderbookService {
			return exchange.NewMockOrderbookService(t)
		}),
		nil,
	)

	exchanges := factory.CreateAllExchanges(compositeProvider)

	assert.Len(t, exchanges, 5)

	exchangeNames := make([]string, len(exchanges))
	for i, ex := range exchanges {
		exchangeNames[i] = ex.ExchangeName()
	}

	expectedNames := []string{
		"binance_spot", "binance_futures", "binance_us",
		"bybit_spot", "bybit_futures",
	}

	assert.ElementsMatch(t, expectedNames, exchangeNames)
}

func TestExchangeFactory_CreateExchangeValidatesConfig(t *testing.T) {
	t.Parallel()

	mockUserService := exchange.NewMockuserIDLister(t)
	mockUserSettingsService := exchange.NewMockuserSettingsLister(t)
	mockHTTPRequestService := exchange.NewMockhttpClient(t)
	mockFoundVolumesService := exchange.NewMockfoundVolumeWriter(t)
	mockExchangeService := exchange.NewMockexchangeRegistrar(t)
	mockPairService := exchange.NewMockpairBatchAdder(t)

	factory := exchange.NewExchangeFactory(
		mockUserService,
		mockUserSettingsService,
		mockHTTPRequestService,
		mockFoundVolumesService,
		mockExchangeService,
		mockPairService,
		exchange.OrderbookFactory(func() exchange.OrderbookService {
			return exchange.NewMockOrderbookService(t)
		}),
		nil,
	)

	testCases := []struct {
		name   string
		config exchange.ExchangeConfig
	}{
		{
			name: "Empty name config",
			config: exchange.ExchangeConfig{
				Name:                "",
				PairsURL:            "https://api.test.com/pairs",
				OrderbookURL:        "https://api.test.com/orderbook",
				TimeBetweenRequests: 1 * time.Second,
				URLFormatter: func(url, pair string) string {
					return url + pair
				},
				OrderbookParser: func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
					return [][]interface{}{}, [][]interface{}{}, nil
				},
				ExchangePairsParser: func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
					return []models.ExchangePairs{}, nil
				},
			},
		},
		{
			name: "Zero time between requests",
			config: exchange.ExchangeConfig{
				Name:                "test_exchange",
				PairsURL:            "https://api.test.com/pairs",
				OrderbookURL:        "https://api.test.com/orderbook",
				TimeBetweenRequests: 0,
				URLFormatter: func(url, pair string) string {
					return url + pair
				},
				OrderbookParser: func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
					return [][]interface{}{}, [][]interface{}{}, nil
				},
				ExchangePairsParser: func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
					return []models.ExchangePairs{}, nil
				},
			},
		},
	}

	for _, tt := range testCases {
		tc := tt

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := factory.CreateExchange(tc.config)
			assert.NotNil(t, result)
		})
	}
}
