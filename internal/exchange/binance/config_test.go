package binance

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

	t.Run("Returns all three Binance configs", func(t *testing.T) {
		t.Parallel()

		provider := New()
		configs := provider.Configs()

		assert.Len(t, configs, 3)

		expectedNames := []string{"binance_spot", "binance_futures", "binance_us"}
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
			"binance_spot":    300 * time.Millisecond,
			"binance_futures": 750 * time.Millisecond,
			"binance_us":      300 * time.Millisecond,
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
			name:          "Find binance_spot",
			searchName:    "binance_spot",
			expectedFound: true,
			expectedName:  "binance_spot",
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
			searchName:    "binance_nonexistent",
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
			searchName:    "bybit_spot",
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
		config, found := provider.ConfigByName("binance_spot")

		require.True(t, found)
		assert.Equal(t, "binance_spot", config.Name)
		assert.Equal(t, "https://api.binance.com/api/v3/exchangeInfo", config.PairsURL)
		assert.Equal(t, "https://api.binance.com/api/v1/depth?symbol=&limit=500", config.OrderbookURL)
		assert.Equal(t, 300*time.Millisecond, config.TimeBetweenRequests)
	})
}

func TestConfigs_FuturesConfig(t *testing.T) {
	t.Parallel()

	t.Run("Futures config has correct values", func(t *testing.T) {
		t.Parallel()

		provider := New()
		config, found := provider.ConfigByName("binance_futures")

		require.True(t, found)
		assert.Equal(t, "binance_futures", config.Name)
		assert.Equal(t, "https://fapi.binance.com/fapi/v1/exchangeInfo", config.PairsURL)
		assert.Equal(t, "https://fapi.binance.com/fapi/v1/depth?symbol=&limit=500", config.OrderbookURL)
		assert.Equal(t, 750*time.Millisecond, config.TimeBetweenRequests)
	})
}

func TestConfigs_USConfig(t *testing.T) {
	t.Parallel()

	t.Run("US config has correct values", func(t *testing.T) {
		t.Parallel()

		provider := New()
		config, found := provider.ConfigByName("binance_us")

		require.True(t, found)
		assert.Equal(t, "binance_us", config.Name)
		assert.Equal(t, "https://api.binance.us/api/v3/exchangeInfo", config.PairsURL)
		assert.Equal(t, "https://api.binance.us/api/v3/depth?symbol=&limit=500", config.OrderbookURL)
		assert.Equal(t, 300*time.Millisecond, config.TimeBetweenRequests)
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
			inputURL:    "https://api.binance.com/api/v1/depth?symbol=&limit=500",
			inputPair:   "BTC/USDT",
			expectedURL: "https://api.binance.com/api/v1/depth?symbol=BTCUSDT&limit=500",
		},
		{
			name:        "Format ETH/BTC pair",
			inputURL:    "https://fapi.binance.com/fapi/v1/depth?symbol=&limit=500",
			inputPair:   "ETH/BTC",
			expectedURL: "https://fapi.binance.com/fapi/v1/depth?symbol=ETHBTC&limit=500",
		},
		{
			name:        "Handle empty pair",
			inputURL:    "https://api.binance.com/api/v1/depth?symbol=&limit=500",
			inputPair:   "",
			expectedURL: "https://api.binance.com/api/v1/depth?symbol=&limit=500",
		},
		{
			name:        "Handle pair without slash",
			inputURL:    "https://api.binance.com/api/v1/depth?symbol=&limit=500",
			inputPair:   "BTCUSDT",
			expectedURL: "https://api.binance.com/api/v1/depth?symbol=BTCUSDT&limit=500",
		},
		{
			name:        "Format complex pair with multiple slashes",
			inputURL:    "https://api.binance.us/api/v3/depth?symbol=&limit=500",
			inputPair:   "DOGE/USDT",
			expectedURL: "https://api.binance.us/api/v3/depth?symbol=DOGEUSDT&limit=500",
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("binance_spot")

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
				"asks": [["100.0", "1.0"], ["101.0", "2.0"]],
				"bids": [["99.0", "1.5"], ["98.0", "2.5"]]
			}`,
			expectError: false,
			expectedLen: 2,
		},
		{
			name: "Empty orderbook",
			jsonData: `{
				"asks": [],
				"bids": []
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
			name: "Missing asks field",
			jsonData: `{
				"bids": [["99.0", "1.5"]]
			}`,
			expectError: false,
			expectedLen: 0,
		},
		{
			name: "Missing bids field",
			jsonData: `{
				"asks": [["100.0", "1.0"]]
			}`,
			expectError: false,
			expectedLen: 1,
		},
		{
			name: "Large orderbook",
			jsonData: `{
				"asks": [["100.0", "1.0"], ["101.0", "2.0"], ["102.0", "3.0"], ["103.0", "4.0"], ["104.0", "5.0"]],
				"bids": [["99.0", "1.5"], ["98.0", "2.5"], ["97.0", "3.5"], ["96.0", "4.5"], ["95.0", "5.5"]]
			}`,
			expectError: false,
			expectedLen: 5,
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("binance_spot")

			asks, bids, err := config.OrderbookParser([]byte(tt.jsonData))

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, asks, tt.expectedLen)

				if tt.name == "Missing asks field" {
					assert.Len(t, asks, 0)
					assert.Len(t, bids, 1)
				} else if tt.name == "Missing bids field" {
					assert.Len(t, asks, 1)
					assert.Len(t, bids, 0)
				} else {
					assert.Len(t, bids, tt.expectedLen)
				}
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
		description  string
	}{
		{
			name: "Valid pairs JSON",
			jsonData: `{
				"symbols": [
					{"baseAsset": "BTC", "quoteAsset": "USDT"},
					{"baseAsset": "ETH", "quoteAsset": "USDT"},
					{"baseAsset": "BNB", "quoteAsset": "BTC"}
				]
			}`,
			exchangeName: "binance_spot",
			expectError:  false,
			expectedLen:  3,
			expectedPair: "BTC/USDT",
			description:  "Should parse all valid symbols",
		},
		{
			name: "Valid pairs JSON with BUSD filter",
			jsonData: `{
				"symbols": [
					{"baseAsset": "BTC", "quoteAsset": "USDT"},
					{"baseAsset": "ETH", "quoteAsset": "BUSD"},
					{"baseAsset": "BNB", "quoteAsset": "BTC"},
					{"baseAsset": "ADA", "quoteAsset": "BUSD"}
				]
			}`,
			exchangeName: "binance_spot",
			expectError:  false,
			expectedLen:  2,
			expectedPair: "BTC/USDT",
			description:  "Should filter out BUSD pairs",
		},
		{
			name: "Empty symbols list",
			jsonData: `{
				"symbols": []
			}`,
			exchangeName: "binance_spot",
			expectError:  false,
			expectedLen:  0,
			expectedPair: "",
			description:  "Should handle empty symbols list",
		},
		{
			name:         "Invalid JSON",
			jsonData:     `{"invalid": json}`,
			exchangeName: "binance_spot",
			expectError:  true,
			expectedLen:  0,
			expectedPair: "",
			description:  "Should return error for invalid JSON",
		},
		{
			name:         "Empty input",
			jsonData:     ``,
			exchangeName: "binance_spot",
			expectError:  true,
			expectedLen:  0,
			expectedPair: "",
			description:  "Should return error for empty input",
		},
		{
			name: "Missing symbols field",
			jsonData: `{
				"data": [
					{"baseAsset": "BTC", "quoteAsset": "USDT"}
				]
			}`,
			exchangeName: "binance_spot",
			expectError:  false,
			expectedLen:  0,
			expectedPair: "",
			description:  "Should handle missing symbols field gracefully",
		},
		{
			name: "Only BUSD pairs",
			jsonData: `{
				"symbols": [
					{"baseAsset": "ETH", "quoteAsset": "BUSD"},
					{"baseAsset": "BTC", "quoteAsset": "BUSD"},
					{"baseAsset": "ADA", "quoteAsset": "BUSD"}
				]
			}`,
			exchangeName: "binance_spot",
			expectError:  false,
			expectedLen:  0,
			expectedPair: "",
			description:  "Should filter out all BUSD pairs",
		},
		{
			name: "Mixed case assets",
			jsonData: `{
				"symbols": [
					{"baseAsset": "btc", "quoteAsset": "usdt"},
					{"baseAsset": "ETH", "quoteAsset": "BTC"}
				]
			}`,
			exchangeName: "binance_futures",
			expectError:  false,
			expectedLen:  2,
			expectedPair: "btc/usdt",
			description:  "Should handle mixed case assets",
		},
	}

	for _, tc := range tests {
		tt := tc

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider := New()
			config, _ := provider.ConfigByName("binance_spot")

			pairs, err := config.ExchangePairsParser(tt.exchangeName, []byte(tt.jsonData))

			if tt.expectError {
				assert.Error(t, err, tt.description)
			} else {
				assert.NoError(t, err, tt.description)
				assert.Len(t, pairs, tt.expectedLen, tt.description)

				if tt.expectedLen > 0 {
					assert.Equal(t, tt.expectedPair, pairs[0].Pair, tt.description)
					assert.Equal(t, tt.exchangeName, pairs[0].Exchange, tt.description)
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

func TestConfigs_DifferentDomains(t *testing.T) {
	t.Parallel()

	t.Run("Each exchange type has correct domain", func(t *testing.T) {
		t.Parallel()

		provider := New()

		spotConfig, _ := provider.ConfigByName("binance_spot")
		futuresConfig, _ := provider.ConfigByName("binance_futures")
		usConfig, _ := provider.ConfigByName("binance_us")

		assert.Contains(t, spotConfig.PairsURL, "api.binance.com")
		assert.Contains(t, spotConfig.OrderbookURL, "api.binance.com")

		assert.Contains(t, futuresConfig.PairsURL, "fapi.binance.com")
		assert.Contains(t, futuresConfig.OrderbookURL, "fapi.binance.com")

		assert.Contains(t, usConfig.PairsURL, "api.binance.us")
		assert.Contains(t, usConfig.OrderbookURL, "api.binance.us")
	})
}

func TestConfigs_APIVersions(t *testing.T) {
	t.Parallel()

	t.Run("Each exchange type uses correct API version", func(t *testing.T) {
		t.Parallel()

		provider := New()

		spotConfig, _ := provider.ConfigByName("binance_spot")
		futuresConfig, _ := provider.ConfigByName("binance_futures")
		usConfig, _ := provider.ConfigByName("binance_us")

		assert.Contains(t, spotConfig.PairsURL, "/api/v3/exchangeInfo")
		assert.Contains(t, spotConfig.OrderbookURL, "/api/v1/depth")

		assert.Contains(t, futuresConfig.PairsURL, "/fapi/v1/exchangeInfo")
		assert.Contains(t, futuresConfig.OrderbookURL, "/fapi/v1/depth")

		assert.Contains(t, usConfig.PairsURL, "/api/v3/exchangeInfo")
		assert.Contains(t, usConfig.OrderbookURL, "/api/v3/depth")
	})
}

func TestConfigs_OrderbookLimits(t *testing.T) {
	t.Parallel()

	t.Run("All configs use limit=500", func(t *testing.T) {
		t.Parallel()

		provider := New()
		configs := provider.Configs()

		for _, config := range configs {
			assert.Contains(t, config.OrderbookURL, "limit=500",
				"Config %s should have limit=500", config.Name)
		}
	})
}

func TestConfigs_BUSDFilteringBehavior(t *testing.T) {
	t.Parallel()

	t.Run("BUSD filtering works correctly", func(t *testing.T) {
		t.Parallel()

		provider := New()
		config, _ := provider.ConfigByName("binance_spot")

		jsonData := `{
			"symbols": [
				{"baseAsset": "BTC", "quoteAsset": "USDT"},
				{"baseAsset": "ETH", "quoteAsset": "BUSD"},
				{"baseAsset": "BNB", "quoteAsset": "BTC"},
				{"baseAsset": "ADA", "quoteAsset": "BUSD"},
				{"baseAsset": "DOT", "quoteAsset": "USDT"}
			]
		}`

		pairs, err := config.ExchangePairsParser("binance_spot", []byte(jsonData))

		assert.NoError(t, err)
		assert.Len(t, pairs, 3)

		for _, pair := range pairs {
			assert.NotContains(t, pair.Pair, "BUSD",
				"Pair %s should not contain BUSD", pair.Pair)
		}

		expectedPairs := []string{"BTC/USDT", "BNB/BTC", "DOT/USDT"}
		actualPairs := make([]string, len(pairs))
		for i, pair := range pairs {
			actualPairs[i] = pair.Pair
		}
		assert.ElementsMatch(t, expectedPairs, actualPairs)
	})
}
