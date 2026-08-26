package bybit

import (
	"cvs/internal/exchange"
	"cvs/internal/exchange/bybit/dto"
	"cvs/internal/models"
	"strings"
	"time"

	"github.com/goccy/go-json"
)

// Configs provides configurations for all Bybit exchange variants
type Configs struct{}

// New creates a new instance of Configs
func New() *Configs {
	return &Configs{}
}

// Configs returns all available exchange configurations for Bybit
func (c *Configs) Configs() []exchange.ExchangeConfig {
	return []exchange.ExchangeConfig{
		c.createSpotConfig(),
		c.createFuturesConfig(),
	}
}

// ConfigByName finds and returns a specific exchange configuration by name
func (c *Configs) ConfigByName(name string) (exchange.ExchangeConfig, bool) {
	configs := c.Configs()
	for _, config := range configs {
		if config.Name == name {
			return config, true
		}
	}
	return exchange.ExchangeConfig{}, false
}

// createSpotConfig creates configuration for Bybit spot market
// Rate limit: 120 req/s per IP, all public endpoints have weight = 1
// Min interval: 1s / 120 = 8.33ms, with 20% safety margin = 10ms
// Documentation: https://bybit-exchange.github.io/docs/v5/rate-limit
func (c *Configs) createSpotConfig() exchange.ExchangeConfig {
	return exchange.ExchangeConfig{
		Name:                "bybit_spot",
		PairsURL:            "https://api.bybit.com/v5/market/instruments-info?category=spot",
		OrderbookURL:        "https://api.bybit.com/v5/market/orderbook?category=spot&symbol=&limit=200",
		TimeBetweenRequests: 10 * time.Millisecond,
		URLFormatter:        c.createURLFormatter(),
		OrderbookParser:     c.createOrderbookParser(),
		ExchangePairsParser: c.createExchangePairsParser(),
	}
}

// createFuturesConfig creates configuration for Bybit futures market
// Rate limit: 600 req/s per IP, all public endpoints have weight = 1
// Min interval: 1s / 600 = 1.67ms, with 20% safety margin = 2ms
// Documentation: https://bybit-exchange.github.io/docs/v5/rate-limit
func (c *Configs) createFuturesConfig() exchange.ExchangeConfig {
	return exchange.ExchangeConfig{
		Name:                "bybit_futures",
		PairsURL:            "https://api.bybit.com/v5/market/instruments-info?category=linear",
		OrderbookURL:        "https://api.bybit.com/v5/market/orderbook?category=linear&symbol=&limit=200",
		TimeBetweenRequests: 2 * time.Millisecond,
		URLFormatter:        c.createURLFormatter(),
		OrderbookParser:     c.createOrderbookParser(),
		ExchangePairsParser: c.createExchangePairsParser(),
	}
}

// createURLFormatter creates a URL formatter function that replaces the symbol placeholder
func (c *Configs) createURLFormatter() exchange.URLFormatterFunc {
	return func(url, pair string) string {
		pairFormatted := strings.Replace(pair, "/", "", -1)
		replacer := strings.NewReplacer("symbol=", "symbol="+pairFormatted)
		return replacer.Replace(url)
	}
}

// createOrderbookParser creates a parser function for Bybit orderbook responses
func (c *Configs) createOrderbookParser() exchange.OrderbookParserFunc {
	return func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
		var model dto.BybitOrderbookJSONResponse
		err := json.Unmarshal(bodyBytes, &model)
		return model.Result.Asks, model.Result.Bids, err
	}
}

// createExchangePairsParser creates a parser function for Bybit pairs responses
func (c *Configs) createExchangePairsParser() exchange.ExchangePairsParserFunc {
	return func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
		var model dto.BybitPairsJSONResponse
		err := json.Unmarshal(bodyBytes, &model)
		if err != nil {
			return []models.ExchangePairs{}, exchange.ErrUnmarshal("exchange pairs", exchangeName)
		}

		var exchangePairsSlice []models.ExchangePairs
		for _, item := range model.Result.List {
			exchangePairsSlice = append(exchangePairsSlice, models.ExchangePairs{
				Pair:     item.BaseCoin + "/" + item.QuoteCoin,
				Exchange: exchangeName,
			})
		}

		return exchangePairsSlice, nil
	}
}
