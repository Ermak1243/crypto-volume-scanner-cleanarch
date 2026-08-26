package bybit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("Creates valid provider", func(t *testing.T) {
		t.Parallel()

		provider := New()

		assert.NotNil(t, provider)
		assert.IsType(t, &Configs{}, provider)
	})
}

func TestConfigs_Configs(t *testing.T) {
	t.Parallel()

	t.Run("Returns both Bybit configs", func(t *testing.T) {
		t.Parallel()

		provider := New()
		configs := provider.Configs()

		assert.Len(t, configs, 2)

		expectedNames := []string{"bybit_spot", "bybit_futures"}
		actualNames := make([]string, len(configs))
		for i, config := range configs {
			actualNames[i] = config.Name
		}

		assert.ElementsMatch(t, expectedNames, actualNames)
	})

	t.Run("All configs have required fields", func(t *testing.T) {
		t.Parallel()

		provider := New()
		configs := provider.Configs()

		expectedIntervals := map[string]time.Duration{
			"bybit_spot":    10 * time.Millisecond,
			"bybit_futures": 2 * time.Millisecond,
		}

		for _, config := range configs {
			assert.NotEmpty(t, config.Name)
			assert.NotEmpty(t, config.PairsURL)
			assert.NotEmpty(t, config.OrderbookURL)
			assert.Equal(t, expectedIntervals[config.Name], config.TimeBetweenRequests)
			assert.NotNil(t, config.URLFormatter)
			assert.NotNil(t, config.OrderbookParser)
			assert.NotNil(t, config.ExchangePairsParser)
		}
	})
}

func TestConfigs_ConfigByName(t *testing.T) {
	t.Parallel()

	provider := New()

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
			name:          "Find bybit_futures",
			searchName:    "bybit_futures",
			expectedFound: true,
			expectedName:  "bybit_futures",
		},
		{
			name:          "Not found - nonexistent",
			searchName:    "bybit_nonexistent",
			expectedFound: false,
			expectedName:  "",
		},
		{
			name:          "Not found - empty string",
			searchName:    "",
			expectedFound: false,
			expectedName:  "",
		},
		{
			name:          "Not found - different exchange",
			searchName:    "binance_spot",
			expectedFound: false,
			expectedName:  "",
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config, found := provider.ConfigByName(tt.searchName)

			assert.Equal(t, tt.expectedFound, found)
			assert.Equal(t, tt.expectedName, config.Name)

			if found {
				assert.NotEmpty(t, config.PairsURL)
				assert.NotEmpty(t, config.OrderbookURL)
				assert.NotNil(t, config.URLFormatter)
				assert.NotNil(t, config.OrderbookParser)
				assert.NotNil(t, config.ExchangePairsParser)
			}
		})
	}
}

func TestConfigs_SpotConfig(t *testing.T) {
	t.Parallel()

	t.Run("Spot config has correct values", func(t *testing.T) {
		t.Parallel()

		provider := New()
		config, found := provider.ConfigByName("bybit_spot")

		require.True(t, found)
		assert.Equal(t, "bybit_spot", config.Name)
		assert.Equal(t, "https://api.bybit.com/v5/market/instruments-info?category=spot", config.PairsURL)
		assert.Equal(t, "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200", config.OrderbookURL)
		assert.Equal(t, 10*time.Millisecond, config.TimeBetweenRequests)
	})
}

func TestConfigs_FuturesConfig(t *testing.T) {
	t.Parallel()

	t.Run("Futures config has correct values", func(t *testing.T) {
		t.Parallel()

		provider := New()
		config, found := provider.ConfigByName("bybit_futures")

		require.True(t, found)
		assert.Equal(t, "bybit_futures", config.Name)
		assert.Equal(t, "https://api.bybit.com/v5/market/instruments-info?category=linear", config.PairsURL)
		assert.Equal(t, "https://api.bybit.com/v5/market/orderbook?category=linear&symbol=&limit=200", config.OrderbookURL)
		assert.Equal(t, 2*time.Millisecond, config.TimeBetweenRequests)
	})
}

func TestConfigs_URLFormatter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		inputURL    string
		inputPair   string
		expectedURL string
	}{
		{
			name:        "Format BTC/USDT pair",
			inputURL:    "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
			inputPair:   "BTC/USDT",
			expectedURL: "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=BTCUSDT&limit=200",
		},
		{
			name:        "Format ETH/BTC pair",
			inputURL:    "https://api.bybit.com/v5/market/orderbook?category=linear&symbol=&limit=200",
			inputPair:   "ETH/BTC",
			expectedURL: "https://api.bybit.com/v5/market/orderbook?category=linear&symbol=ETHBTC&limit=200",
		},
		{
			name:        "Handle empty pair",
			inputURL:    "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
			inputPair:   "",
			expectedURL: "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
		},
		{
			name:        "Handle pair without slash",
			inputURL:    "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
			inputPair:   "BTCUSDT",
			expectedURL: "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=BTCUSDT&limit=200",
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("bybit_spot")

			result := config.URLFormatter(tt.inputURL, tt.inputPair)
			assert.Equal(t, tt.expectedURL, result)
		})
	}
}

func TestConfigs_OrderbookParser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		jsonData    string
		expectError bool
		expectedLen int
	}{
		{
			name: "Valid orderbook JSON",
			jsonData: `{
				"result": {
					"a": [["100.0", "1.0"], ["101.0", "2.0"]],
					"b": [["99.0", "1.5"], ["98.0", "2.5"]]
				}
			}`,
			expectError: false,
			expectedLen: 2,
		},
		{
			name: "Empty orderbook",
			jsonData: `{
				"result": {
					"a": [],
					"b": []
				}
			}`,
			expectError: false,
			expectedLen: 0,
		},
		{
			name:        "Invalid JSON",
			jsonData:    `{"invalid": json}`,
			expectError: true,
			expectedLen: 0,
		},
		{
			name:        "Empty input",
			jsonData:    ``,
			expectError: true,
			expectedLen: 0,
		},
		{
			name: "Missing result field",
			jsonData: `{
				"a": [["100.0", "1.0"]],
				"b": [["99.0", "1.5"]]
			}`,
			expectError: false,
			expectedLen: 0,
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("bybit_spot")

			asks, bids, err := config.OrderbookParser([]byte(tt.jsonData))

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, asks, tt.expectedLen)
				assert.Len(t, bids, tt.expectedLen)
			}
		})
	}
}

func TestConfigs_ExchangePairsParser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		jsonData     string
		exchangeName string
		expectError  bool
		expectedLen  int
		expectedPair string
	}{
		{
			name: "Valid pairs JSON",
			jsonData: `{
				"result": {
					"list": [
						{"baseCoin": "BTC", "quoteCoin": "USDT"},
						{"baseCoin": "ETH", "quoteCoin": "USDT"},
						{"baseCoin": "BNB", "quoteCoin": "BTC"}
					]
				}
			}`,
			exchangeName: "bybit_spot",
			expectError:  false,
			expectedLen:  3,
			expectedPair: "BTC/USDT",
		},
		{
			name: "Empty list",
			jsonData: `{
				"result": {
					"list": []
				}
			}`,
			exchangeName: "bybit_spot",
			expectError:  false,
			expectedLen:  0,
			expectedPair: "",
		},
		{
			name:         "Invalid JSON",
			jsonData:     `{"invalid": json}`,
			exchangeName: "bybit_spot",
			expectError:  true,
			expectedLen:  0,
			expectedPair: "",
		},
		{
			name:         "Empty input",
			jsonData:     ``,
			exchangeName: "bybit_spot",
			expectError:  true,
			expectedLen:  0,
			expectedPair: "",
		},
		{
			name: "Missing result field",
			jsonData: `{
				"list": [
					{"baseCoin": "BTC", "quoteCoin": "USDT"}
				]
			}`,
			exchangeName: "bybit_spot",
			expectError:  false,
			expectedLen:  0,
			expectedPair: "",
		},
		{
			name: "Test fixed bug - BaseCoin/QuoteCoin not BaseCoin/BaseCoin",
			jsonData: `{
				"result": {
					"list": [
						{"baseCoin": "BTC", "quoteCoin": "USDT"}
					]
				}
			}`,
			exchangeName: "bybit_spot",
			expectError:  false,
			expectedLen:  1,
			expectedPair: "BTC/USDT",
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("bybit_spot")

			pairs, err := config.ExchangePairsParser(tt.exchangeName, []byte(tt.jsonData))

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, pairs, tt.expectedLen)

				if tt.expectedLen > 0 {
					assert.Equal(t, tt.expectedPair, pairs[0].Pair)
					assert.Equal(t, tt.exchangeName, pairs[0].Exchange)
				}
			}
		})
	}
}

func TestConfigs_ConfigsIndependence(t *testing.T) {
	t.Parallel()

	t.Run("Each config has independent functions", func(t *testing.T) {
		t.Parallel()

		provider := New()
		configs := provider.Configs()

		for i := range configs {
			for j := range configs {
				if i != j {
					result1 := configs[i].URLFormatter("test?symbol=", "BTC/USDT")
					result2 := configs[j].URLFormatter("test?symbol=", "ETH/BTC")

					assert.Equal(t, "test?symbol=BTCUSDT", result1)
					assert.Equal(t, "test?symbol=ETHBTC", result2)
				}
			}
		}
	})
}

func TestConfigs_DifferentCategories(t *testing.T) {
	t.Parallel()

	t.Run("Spot and Futures have different categories in URLs", func(t *testing.T) {
		t.Parallel()

		provider := New()

		spotConfig, _ := provider.ConfigByName("bybit_spot")
		futuresConfig, _ := provider.ConfigByName("bybit_futures")

		assert.Contains(t, spotConfig.PairsURL, "category=spot")
		assert.Contains(t, spotConfig.OrderbookURL, "category=spot")

		assert.Contains(t, futuresConfig.PairsURL, "category=linear")
		assert.Contains(t, futuresConfig.OrderbookURL, "category=linear")
	})
}
