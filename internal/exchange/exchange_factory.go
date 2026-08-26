package exchange

import (
	"cvs/internal/models"
	"cvs/pkg/logger"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// ExchangeFactory creates instances of exchanges
type ExchangeFactory struct {
	user         userIDLister
	userSettings userSettingsLister
	httpRequest  httpClient
	foundVolumes foundVolumeWriter
	exchange     exchangeRegistrar
	pair         pairBatchAdder
	orderbooks   OrderbookFactory
	logger       *logger.Logger
}

// NewExchangeFactory creates a new exchange factory
func NewExchangeFactory(
	user userIDLister,
	userSettings userSettingsLister,
	httpRequest httpClient,
	foundVolumes foundVolumeWriter,
	exchange exchangeRegistrar,
	pair pairBatchAdder,
	orderbooks OrderbookFactory,
	logger *logger.Logger,
) *ExchangeFactory {
	return &ExchangeFactory{
		user:         user,
		userSettings: userSettings,
		httpRequest:  httpRequest,
		foundVolumes: foundVolumes,
		exchange:     exchange,
		pair:         pair,
		orderbooks:   orderbooks,
		logger:       logger,
	}
}

// CreateExchange creates an exchange based on the provided configuration
func (ef *ExchangeFactory) CreateExchange(config ExchangeConfig) Exchange {
	return &exchangeData{
		user:                   ef.user,
		exchange:               ef.exchange,
		pair:                   ef.pair,
		userSettings:           ef.userSettings,
		httpRequest:            ef.httpRequest,
		foundVolumes:           ef.foundVolumes,
		logger:                 ef.logger,
		rateLimiter:            newRateLimiter(config.Name, config.TimeBetweenRequests, config.RateLimit.mergedWithDefaults(), ef.logger),
		exchangeName:           config.Name,
		pairsURL:               config.PairsURL,
		orderbookURL:           config.OrderbookURL,
		urlFormatter:           config.URLFormatter,
		orderbookJsonParse:     config.OrderbookParser,
		exchangePairsJsonParse: config.ExchangePairsParser,
		orderbook:              ef.orderbooks(),
		subscribedPairs:        cmap.New[bool](),
		allPairs:               cmap.New[models.ExchangePairs](),
	}
}

// CreateAllExchanges creates all exchanges based on the configuration provider
func (ef *ExchangeFactory) CreateAllExchanges(configProvider ExchangeConfigs) []Exchange {
	configs := configProvider.Configs()
	exchanges := make([]Exchange, 0, len(configs))

	for _, config := range configs {
		exchanges = append(exchanges, ef.CreateExchange(config))
	}

	return exchanges
}
