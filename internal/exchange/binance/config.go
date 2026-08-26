package binance

import (
	"cvs/internal/exchange"
	"cvs/internal/exchange/binance/dto"
	"cvs/internal/models"
	"strings"
	"time"

	"github.com/goccy/go-json"
)

// Configs provides configurations for all Binance variants (spot, futures, US)
type Configs struct{}

// New creates and returns a new Configs instance
func New() *Configs {
	return &Configs{}
}

// Configs returns all available Binance exchange configurations
func (c *Configs) Configs() []exchange.ExchangeConfig {
	return []exchange.ExchangeConfig{
		c.createSpotConfig(),
		c.createFuturesConfig(),
		c.createUSConfig(),
	}
}

// ConfigByName finds and returns a specific Binance configuration by name
func (c *Configs) ConfigByName(name string) (exchange.ExchangeConfig, bool) {
	configs := c.Configs()
	for _, config := range configs {
		if config.Name == name {
			return config, true
		}
	}
	return exchange.ExchangeConfig{}, false
}

// createSpotConfig creates and returns the configuration for Binance Spot exchange
// Rate limit: 6000 weight/min per IP (updated Sep 2024)
// depth?limit=500 weight: 25 (updated Oct 2024)
// Min interval: 60s / (6000/25) = 250ms, with 20% safety margin = 300ms
// Documentation: https://developers.binance.com/en/docs/products/spot/rest-api
func (c *Configs) createSpotConfig() exchange.ExchangeConfig {
	return exchange.ExchangeConfig{
		Name:                "binance_spot",
		PairsURL:            "https://api.binance.com/api/v3/exchangeInfo",
		OrderbookURL:        "https://api.binance.com/api/v1/depth?symbol=&limit=500",
		TimeBetweenRequests: 300 * time.Millisecond,
		URLFormatter:        c.createURLFormatter(),
		OrderbookParser:     c.createOrderbookParser(),
		ExchangePairsParser: c.createExchangePairsParser(),
		RateLimit: exchange.RateLimitConfig{
			UsedWeightHeader: "X-MBX-USED-WEIGHT-1M",
			WeightLimit:      6000,
		},
	}
}

// createFuturesConfig creates and returns the configuration for Binance Futures exchange
// Rate limit: 2400 weight/min per IP
// depth?limit=500 weight: 25
// Min interval: 60s / (2400/25) = 625ms, with 20% safety margin = 750ms
// Documentation: https://developers.binance.com/en/docs/products/derivatives-trading-usds-futures/general-info
func (c *Configs) createFuturesConfig() exchange.ExchangeConfig {
	return exchange.ExchangeConfig{
		Name:                "binance_futures",
		PairsURL:            "https://fapi.binance.com/fapi/v1/exchangeInfo",
		OrderbookURL:        "https://fapi.binance.com/fapi/v1/depth?symbol=&limit=500",
		TimeBetweenRequests: 750 * time.Millisecond,
		URLFormatter:        c.createURLFormatter(),
		OrderbookParser:     c.createOrderbookParser(),
		ExchangePairsParser: c.createExchangePairsParser(),
		RateLimit: exchange.RateLimitConfig{
			UsedWeightHeader: "X-MBX-USED-WEIGHT-1M",
			WeightLimit:      2400,
		},
	}
}

// createUSConfig creates and returns the configuration for Binance US exchange
// Rate limit: 6000 weight/min per IP (updated 2024)
// depth?limit=500 weight: 25 (101-500 levels)
// Min interval: 60s / (6000/25) = 250ms, with 20% safety margin = 300ms
// Documentation: https://docs.binance.us/
func (c *Configs) createUSConfig() exchange.ExchangeConfig {
	return exchange.ExchangeConfig{
		Name:                "binance_us",
		PairsURL:            "https://api.binance.us/api/v3/exchangeInfo",
		OrderbookURL:        "https://api.binance.us/api/v3/depth?symbol=&limit=500",
		TimeBetweenRequests: 300 * time.Millisecond,
		URLFormatter:        c.createURLFormatter(),
		OrderbookParser:     c.createOrderbookParser(),
		ExchangePairsParser: c.createExchangePairsParser(),
		RateLimit: exchange.RateLimitConfig{
			UsedWeightHeader: "X-MBX-USED-WEIGHT-1M",
			WeightLimit:      6000,
		},
	}
}

// createURLFormatter creates a URL formatter function specific to Binance's API requirements
func (c *Configs) createURLFormatter() exchange.URLFormatterFunc {
	return func(url, pair string) string {
		pairFormatted := strings.Replace(pair, "/", "", -1)
		replacer := strings.NewReplacer("symbol=", "symbol="+pairFormatted)
		return replacer.Replace(url)
	}
}

// createOrderbookParser creates an orderbook parser function for Binance's response format
func (c *Configs) createOrderbookParser() exchange.OrderbookParserFunc {
	return func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error) {
		var model dto.BinanceOrderbookJSONResponse
		err := json.Unmarshal(bodyBytes, &model)
		return model.Asks, model.Bids, err
	}
}

// createExchangePairsParser creates a parser function for Binance's pairs response
func (c *Configs) createExchangePairsParser() exchange.ExchangePairsParserFunc {
	return func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error) {
		var model dto.BinancePairsJSONResponse
		err := json.Unmarshal(bodyBytes, &model)
		if err != nil {
			return []models.ExchangePairs{}, exchange.ErrUnmarshal("exchange pairs", exchangeName)
		}

		var exchangePairsSlice []models.ExchangePairs
		for _, symbol := range model.Symbols {
			if symbol.QuoteAsset == "BUSD" {
				continue
			}

			exchangePairsSlice = append(exchangePairsSlice, models.ExchangePairs{
				Pair:     symbol.BaseAsset + "/" + symbol.QuoteAsset,
				Exchange: exchangeName,
			})
		}

		return exchangePairsSlice, nil
	}
}
