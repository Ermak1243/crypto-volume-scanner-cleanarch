package exchange_test

import (
	"cvs/internal/exchange"
	"cvs/internal/exchange/binance"
	"cvs/internal/exchange/bybit"
	exchangemocks "cvs/internal/exchange/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCompositeConfigs(t *testing.T) {
	t.Parallel()

	t.Run("Creates provider with no providers", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()

		assert.NotNil(t, provider)
		assert.IsType(t, &exchange.CompositeConfigs{}, provider)
	})

	t.Run("Creates provider with single provider", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		provider := exchange.NewCompositeConfigs(bybitProvider)

		assert.NotNil(t, provider)
		assert.IsType(t, &exchange.CompositeConfigs{}, provider)
	})

	t.Run("Creates provider with multiple providers", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		binanceProvider := binance.New()
		provider := exchange.NewCompositeConfigs(bybitProvider, binanceProvider)

		assert.NotNil(t, provider)
		assert.IsType(t, &exchange.CompositeConfigs{}, provider)
	})
}

func TestCompositeConfigs_Configs(t *testing.T) {
	t.Parallel()

	t.Run("Returns empty slice with no providers", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()
		configs := provider.Configs()

		assert.Empty(t, configs)
	})

	t.Run("Returns configs from single provider", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		provider := exchange.NewCompositeConfigs(bybitProvider)
		configs := provider.Configs()

		assert.Len(t, configs, 2) // Bybit has 2 configs

		expectedNames := []string{"bybit_spot", "bybit_futures"}
		actualNames := make([]string, len(configs))
		for i, config := range configs {
			actualNames[i] = config.Name
		}
		assert.ElementsMatch(t, expectedNames, actualNames)
	})

	t.Run("Returns configs from multiple providers", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		binanceProvider := binance.New()
		provider := exchange.NewCompositeConfigs(bybitProvider, binanceProvider)
		configs := provider.Configs()

		assert.Len(t, configs, 5) // Bybit (2) + Binance (3) = 5

		expectedNames := []string{
			"bybit_spot", "bybit_futures",
			"binance_spot", "binance_futures", "binance_us",
		}
		actualNames := make([]string, len(configs))
		for i, config := range configs {
			actualNames[i] = config.Name
		}
		assert.ElementsMatch(t, expectedNames, actualNames)
	})

	t.Run("Returns configs with mock providers", func(t *testing.T) {
		t.Parallel()

		mockProvider1 := exchangemocks.NewMockExchangeConfigs(t)
		mockProvider2 := exchangemocks.NewMockExchangeConfigs(t)

		config1 := exchange.ExchangeConfig{
			Name:     "mock_exchange_1",
			PairsURL: "https://api1.com",
		}
		config2 := exchange.ExchangeConfig{
			Name:     "mock_exchange_2",
			PairsURL: "https://api2.com",
		}

		mockProvider1.On("Configs").Return([]exchange.ExchangeConfig{config1})
		mockProvider2.On("Configs").Return([]exchange.ExchangeConfig{config2})

		provider := exchange.NewCompositeConfigs(mockProvider1, mockProvider2)
		configs := provider.Configs()

		assert.Len(t, configs, 2)
		assert.Equal(t, "mock_exchange_1", configs[0].Name)
		assert.Equal(t, "mock_exchange_2", configs[1].Name)

		mockProvider1.AssertExpectations(t)
		mockProvider2.AssertExpectations(t)
	})

	t.Run("Preserves order of providers", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		binanceProvider := binance.New()

		// Test order: Bybit first, then Binance
		provider1 := exchange.NewCompositeConfigs(bybitProvider, binanceProvider)
		configs1 := provider1.Configs()

		// Test order: Binance first, then Bybit
		provider2 := exchange.NewCompositeConfigs(binanceProvider, bybitProvider)
		configs2 := provider2.Configs()

		// Both should have same total length but different order
		assert.Len(t, configs1, 5)
		assert.Len(t, configs2, 5)

		// First provider should start with bybit configs
		assert.Contains(t, configs1[0].Name, "bybit")
		// Second provider should start with binance configs
		assert.Contains(t, configs2[0].Name, "binance")
	})
}

func TestCompositeConfigs_ConfigByName(t *testing.T) {
	t.Parallel()

	provider := exchange.NewCompositeConfigs(
		bybit.New(),
		binance.New(),
	)

	tests := []struct {
		name          string
		searchName    string
		expectedFound bool
		expectedName  string
	}{
		{
			name:          "Find bybit_spot",
			searchName:    "bybit_spot",
			expectedFound: true,
			expectedName:  "bybit_spot",
		},
		{
			name:          "Find binance_futures",
			searchName:    "binance_futures",
			expectedFound: true,
			expectedName:  "binance_futures",
		},
		{
			name:          "Find binance_us",
			searchName:    "binance_us",
			expectedFound: true,
			expectedName:  "binance_us",
		},
		{
			name:          "Not found - nonexistent",
			searchName:    "kraken_spot",
			expectedFound: false,
			expectedName:  "",
		},
		{
			name:          "Not found - empty string",
			searchName:    "",
			expectedFound: false,
			expectedName:  "",
		},
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config, found := provider.ConfigByName(tt.searchName)

			assert.Equal(t, tt.expectedFound, found)
			assert.Equal(t, tt.expectedName, config.Name)

			if found {
				// Verify config completeness for found configs
				assert.NotEmpty(t, config.PairsURL)
				assert.NotEmpty(t, config.OrderbookURL)
				assert.NotNil(t, config.URLFormatter)
				assert.NotNil(t, config.OrderbookParser)
				assert.NotNil(t, config.ExchangePairsParser)
			}
		})
	}
}

func TestCompositeConfigs_GetConfigByName_Priority(t *testing.T) {
	t.Parallel()

	t.Run("Returns config from first provider when multiple have same name", func(t *testing.T) {
		t.Parallel()

		mockProvider1 := exchangemocks.NewMockExchangeConfigs(t)
		mockProvider2 := exchangemocks.NewMockExchangeConfigs(t)

		config1 := exchange.ExchangeConfig{
			Name:     "duplicate_name",
			PairsURL: "https://first-provider.com",
		}

		// Setup mock expectations
		mockProvider1.On("ConfigByName", "duplicate_name").Return(config1, true)
		// mockProvider2 should not be called since first provider returns the config

		provider := exchange.NewCompositeConfigs(mockProvider1, mockProvider2)
		config, found := provider.ConfigByName("duplicate_name")

		assert.True(t, found)
		assert.Equal(t, "duplicate_name", config.Name)
		assert.Equal(t, "https://first-provider.com", config.PairsURL)

		mockProvider1.AssertExpectations(t)
		// mockProvider2 should not have been called
		mockProvider2.AssertNotCalled(t, "GetConfigByName")
	})

	t.Run("Falls back to second provider when first doesn't have config", func(t *testing.T) {
		t.Parallel()

		mockProvider1 := exchangemocks.NewMockExchangeConfigs(t)
		mockProvider2 := exchangemocks.NewMockExchangeConfigs(t)

		config2 := exchange.ExchangeConfig{
			Name:     "test_config",
			PairsURL: "https://second-provider.com",
		}

		// Setup mock expectations
		mockProvider1.On("ConfigByName", "test_config").Return(exchange.ExchangeConfig{}, false)
		mockProvider2.On("ConfigByName", "test_config").Return(config2, true)

		provider := exchange.NewCompositeConfigs(mockProvider1, mockProvider2)
		config, found := provider.ConfigByName("test_config")

		assert.True(t, found)
		assert.Equal(t, "test_config", config.Name)
		assert.Equal(t, "https://second-provider.com", config.PairsURL)

		mockProvider1.AssertExpectations(t)
		mockProvider2.AssertExpectations(t)
	})
}

func TestCompositeConfigs_AddProvider(t *testing.T) {
	t.Parallel()

	t.Run("Add provider increases available configs", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()

		// Initially should have no configs
		configs := provider.Configs()
		assert.Empty(t, configs)

		// Add first provider
		bybitProvider := bybit.New()
		provider.AddProvider(bybitProvider)

		configs = provider.Configs()
		assert.Len(t, configs, 2) // Bybit has 2 configs

		// Add second provider
		binanceProvider := binance.New()
		provider.AddProvider(binanceProvider)

		configs = provider.Configs()
		assert.Len(t, configs, 5) // Bybit (2) + Binance (3) = 5
	})

	t.Run("Add provider makes configs available by name", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()

		// Config should not be found initially
		_, found := provider.ConfigByName("bybit_spot")
		assert.False(t, found)

		// Add provider
		bybitProvider := bybit.New()
		provider.AddProvider(bybitProvider)

		// Config should now be found
		config, found := provider.ConfigByName("bybit_spot")
		assert.True(t, found)
		assert.Equal(t, "bybit_spot", config.Name)
	})

	t.Run("Add nil provider handles gracefully in AddProvider call", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()

		// This should not panic during AddProvider call
		assert.NotPanics(t, func() {
			provider.AddProvider(nil)
		})
	})
}

func TestCompositeConfigs_Providers(t *testing.T) {
	t.Parallel()

	t.Run("Returns empty slice when no providers", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()
		providers := provider.Providers()

		assert.Empty(t, providers)
	})

	t.Run("Returns all added providers", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		binanceProvider := binance.New()

		provider := exchange.NewCompositeConfigs(bybitProvider, binanceProvider)
		providers := provider.Providers()

		assert.Len(t, providers, 2)
		assert.Contains(t, providers, bybitProvider)
		assert.Contains(t, providers, binanceProvider)
	})

	t.Run("Returns providers in correct order", func(t *testing.T) {
		t.Parallel()

		bybitProvider := bybit.New()
		binanceProvider := binance.New()

		provider := exchange.NewCompositeConfigs(bybitProvider, binanceProvider)
		providers := provider.Providers()

		assert.Len(t, providers, 2)
		assert.Equal(t, bybitProvider, providers[0])
		assert.Equal(t, binanceProvider, providers[1])
	})

	t.Run("Returns providers after AddProvider", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs()

		// Initially empty
		providers := provider.Providers()
		assert.Empty(t, providers)

		// Add provider
		bybitProvider := bybit.New()
		provider.AddProvider(bybitProvider)

		// Should now contain the provider
		providers = provider.Providers()
		assert.Len(t, providers, 1)
		assert.Equal(t, bybitProvider, providers[0])
	})
}

func TestCompositeConfigs_IntegrationWithRealProviders(t *testing.T) {
	t.Parallel()

	t.Run("Works correctly with real Bybit and Binance providers", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs(
			bybit.New(),
			binance.New(),
		)

		// Test that all expected configs are available
		expectedConfigs := []string{
			"bybit_spot", "bybit_futures",
			"binance_spot", "binance_futures", "binance_us",
		}

		configs := provider.Configs()
		assert.Len(t, configs, 5)

		// Verify all expected configs are present
		actualNames := make([]string, len(configs))
		for i, config := range configs {
			actualNames[i] = config.Name
		}
		assert.ElementsMatch(t, expectedConfigs, actualNames)

		// Test individual config retrieval
		for _, expectedName := range expectedConfigs {
			config, found := provider.ConfigByName(expectedName)
			assert.True(t, found, "Config %s should be found", expectedName)
			assert.Equal(t, expectedName, config.Name)
			assert.NotEmpty(t, config.PairsURL)
			assert.NotEmpty(t, config.OrderbookURL)
			assert.NotNil(t, config.URLFormatter)
			assert.NotNil(t, config.OrderbookParser)
			assert.NotNil(t, config.ExchangePairsParser)
		}
	})

	t.Run("URL formatters work correctly for all configs", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs(
			bybit.New(),
			binance.New(),
		)

		testCases := []struct {
			configName  string
			testURL     string
			testPair    string
			expectedURL string
		}{
			{
				configName:  "bybit_spot",
				testURL:     "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
				testPair:    "BTC/USDT",
				expectedURL: "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=BTCUSDT&limit=200",
			},
			{
				configName:  "binance_spot",
				testURL:     "https://api.binance.com/api/v1/depth?symbol=&limit=500",
				testPair:    "ETH/BTC",
				expectedURL: "https://api.binance.com/api/v1/depth?symbol=ETHBTC&limit=500",
			},
		}

		for _, tc := range testCases {
			config, found := provider.ConfigByName(tc.configName)
			require.True(t, found, "Config %s should exist", tc.configName)

			result := config.URLFormatter(tc.testURL, tc.testPair)
			assert.Equal(t, tc.expectedURL, result, "URL formatter for %s failed", tc.configName)
		}
	})

	t.Run("Parsers work correctly for all configs", func(t *testing.T) {
		t.Parallel()

		provider := exchange.NewCompositeConfigs(
			bybit.New(),
			binance.New(),
		)

		// Test orderbook parsers
		orderbookTestCases := []struct {
			configName string
			jsonData   string
			expectLen  int
		}{
			{
				configName: "bybit_spot",
				jsonData: `{
					"result": {
						"a": [["100.0", "1.0"]],
						"b": [["99.0", "1.5"]]
					}
				}`,
				expectLen: 1,
			},
			{
				configName: "binance_spot",
				jsonData: `{
					"asks": [["100.0", "1.0"]],
					"bids": [["99.0", "1.5"]]
				}`,
				expectLen: 1,
			},
		}

		for _, tc := range orderbookTestCases {
			config, found := provider.ConfigByName(tc.configName)
			require.True(t, found, "Config %s should exist", tc.configName)

			asks, bids, err := config.OrderbookParser([]byte(tc.jsonData))
			assert.NoError(t, err, "Orderbook parser for %s failed", tc.configName)
			assert.Len(t, asks, tc.expectLen)
			assert.Len(t, bids, tc.expectLen)
		}

		// Test exchange pairs parsers
		pairsTestCases := []struct {
			configName string
			jsonData   string
			expectLen  int
		}{
			{
				configName: "bybit_spot",
				jsonData: `{
					"result": {
						"list": [
							{"baseCoin": "BTC", "quoteCoin": "USDT"}
						]
					}
				}`,
				expectLen: 1,
			},
			{
				configName: "binance_spot",
				jsonData: `{
					"symbols": [
						{"baseAsset": "BTC", "quoteAsset": "USDT"}
					]
				}`,
				expectLen: 1,
			},
		}

		for _, tc := range pairsTestCases {
			config, found := provider.ConfigByName(tc.configName)
			require.True(t, found, "Config %s should exist", tc.configName)

			pairs, err := config.ExchangePairsParser(tc.configName, []byte(tc.jsonData))
			assert.NoError(t, err, "Exchange pairs parser for %s failed", tc.configName)
			assert.Len(t, pairs, tc.expectLen)
			if tc.expectLen > 0 {
				assert.Equal(t, "BTC/USDT", pairs[0].Pair)
				assert.Equal(t, tc.configName, pairs[0].Exchange)
			}
		}
	})
}
