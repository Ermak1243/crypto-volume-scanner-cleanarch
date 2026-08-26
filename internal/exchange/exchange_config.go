package exchange

import (
	"cvs/internal/models"
	"time"
)

// ExchangeConfig contains configuration for a specific exchange
type ExchangeConfig struct {
	Name                string
	PairsURL            string
	OrderbookURL        string
	TimeBetweenRequests time.Duration
	URLFormatter        URLFormatterFunc
	OrderbookParser     OrderbookParserFunc
	ExchangePairsParser ExchangePairsParserFunc
	RateLimit           RateLimitConfig
}

// URLFormatterFunc is a function type for formatting URLs with trading pairs
type URLFormatterFunc func(url, pair string) string

// OrderbookParserFunc is a function type for parsing orderbook responses
type OrderbookParserFunc func(bodyBytes []byte) ([][]any, [][]any, error)

// ExchangePairsParserFunc is a function type for parsing trading pairs responses
type ExchangePairsParserFunc func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error)

// ExchangeConfigs interface defines methods for providing exchange configurations
type ExchangeConfigs interface {
	Configs() []ExchangeConfig
	ConfigByName(name string) (ExchangeConfig, bool)
}
