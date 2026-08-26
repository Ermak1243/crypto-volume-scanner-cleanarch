package exchange

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"cvs/internal/models"
	"cvs/pkg/logger"

	cmap "github.com/orcaman/concurrent-map/v2"
	"go.uber.org/zap"
)

var (
	ErrUnmarshal = func(dataType, exchange string) error {
		return fmt.Errorf("response unmarshal error: %s %s", exchange, dataType)
	}

	errExchange = func(
		log *logger.Logger,
		msg,
		exchangeName,
		url string,
	) {
		log.Error(
			msg,
			zap.String("exchange", exchangeName),
			zap.String("url", url),
		)
	}
)

// Exchange defines the interface for managing exchange operations.
type Exchange interface {
	Run(ctx context.Context)
	ExchangeName() string
	AddPairToSubscribedPairs(pair string)
	DeletePairFromSubscribedPairs(pair string)
	ClearSubscribedPairsStorage()
}

// exchangeData is a concrete implementation of the Exchange interface.
type exchangeData struct {
	user         userIDLister
	exchange     exchangeRegistrar
	pair         pairBatchAdder
	userSettings userSettingsLister
	foundVolumes foundVolumeWriter
	httpRequest  httpClient

	orderbook   OrderbookService
	logger      *logger.Logger
	rateLimiter *rateLimiter

	allPairs        cmap.ConcurrentMap[string, models.ExchangePairs]
	subscribedPairs cmap.ConcurrentMap[string, bool]

	exchangeName string

	pairsURL     string
	orderbookURL string

	urlFormatter           func(url, pair string) string
	orderbookJsonParse     func(bodyBytes []byte) ([][]interface{}, [][]interface{}, error)
	exchangePairsJsonParse func(exchangeName string, bodyBytes []byte) ([]models.ExchangePairs, error)
}

// InitAllExchanges initializes all exchanges using the factory pattern.
func InitAllExchanges(
	user userIDLister,
	userSettings userSettingsLister,
	exchangeSvc exchangeRegistrar,
	pair pairBatchAdder,
	httpRequest httpClient,
	foundVolumes foundVolumeWriter,
	allExchanges *AllExchanges,
	configProvider ExchangeConfigs,
	factory OrderbookFactory,
	logger *logger.Logger,
) {
	f := NewExchangeFactory(
		user,
		userSettings,
		httpRequest,
		foundVolumes,
		exchangeSvc,
		pair,
		factory,
		logger,
	)

	exchanges := f.CreateAllExchanges(configProvider)

	for _, ex := range exchanges {
		allExchanges.Add(ex)
	}
}

// Run starts all exchange operations and blocks until ctx is done.
func (ed *exchangeData) Run(ctx context.Context) {
	_, err := ed.exchange.Add(ctx, models.Exchange{Name: ed.exchangeName})
	if err != nil {
		ed.logger.Error(err, zap.String("exchange", ed.exchangeName))
	}

	ed.fillPairsSubscribedStorage(ctx)
	ed.allPairsOfExchange(ctx)

	var volumeWg sync.WaitGroup
	volumeWg.Add(1)
	go func() {
		defer volumeWg.Done()
		ed.findVolumeInOrderbookPeriodically(ctx)
	}()

	var orderbookWg sync.WaitGroup
	orderbookWg.Add(1)
	go func() {
		defer orderbookWg.Done()
		ed.orderbookPeriodically(ctx)
	}()

	<-ctx.Done()
	volumeWg.Wait()
	orderbookWg.Wait()
}

// allPairsOfExchange retrieves all trading pairs available on the exchange.
func (ed *exchangeData) allPairsOfExchange(ctx context.Context) {
	resp, err := ed.httpRequest.Get(ctx, ed.pairsURL)
	if err != nil {
		errExchange(
			ed.logger,
			"Error while getting all pairs of exchange",
			ed.exchangeName,
			ed.pairsURL,
		)
		return
	}

	bodyBytes, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()

	if ok := ed.rateLimiter.Observe(ctx, resp); !ok {
		return
	}
	if isRateLimited(resp.StatusCode) {
		errExchange(
			ed.logger,
			"Rate limit exceeded while getting all pairs of exchange",
			ed.exchangeName,
			ed.pairsURL,
		)
		return
	}
	if readErr != nil {
		errExchange(
			ed.logger,
			"Body bytes read error",
			ed.exchangeName,
			ed.pairsURL,
		)
		return
	}

	exchangePairsSlice, err := ed.exchangePairsJsonParse(ed.exchangeName, bodyBytes)
	if err != nil {
		errExchange(
			ed.logger,
			err.Error(),
			ed.exchangeName,
			ed.pairsURL,
		)
		return
	}

	ed.setExchangePairsToStorages(ctx, exchangePairsSlice)
}

// fillPairsSubscribedStorage retrieves and stores the subscribed trading pairs.
func (ed *exchangeData) fillPairsSubscribedStorage(ctx context.Context) {
	pairs, err := ed.userSettings.SubscribedPairsByExchange(ctx, ed.exchangeName)
	if err != nil {
		ed.logger.Error(err.Error())
		return
	}

	for _, pair := range pairs {
		ed.subscribedPairs.Set(pair, true)
	}
}

// orderbookDataFromExchange retrieves order book data for a specific trading pair.
func (ed *exchangeData) orderbookDataFromExchange(ctx context.Context, pair string) {
	resp, err := ed.httpRequest.Get(ctx, ed.urlFormatter(ed.orderbookURL, pair))
	if err != nil {
		errExchange(
			ed.logger,
			"Error while getting orderbook",
			ed.exchangeName,
			ed.orderbookURL,
		)
		return
	}

	bodyBytes, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()

	if ok := ed.rateLimiter.Observe(ctx, resp); !ok {
		return
	}
	if isRateLimited(resp.StatusCode) {
		errExchange(
			ed.logger,
			"Rate limit exceeded while getting orderbook",
			ed.exchangeName,
			ed.orderbookURL,
		)
		return
	}
	if readErr != nil {
		errExchange(
			ed.logger,
			"Body bytes read error",
			ed.exchangeName,
			ed.orderbookURL,
		)
		return
	}

	asks, bids, err := ed.orderbookJsonParse(bodyBytes)
	if len(asks) == 0 || len(bids) == 0 || err != nil {
		errExchange(
			ed.logger,
			"Empty asks or bids or error while parsing JSON",
			ed.exchangeName,
			ed.orderbookURL,
		)
		return
	}

	if err := ed.orderbook.Upsert(pair, asks, bids); err != nil {
		ed.logger.Error("Failed to upsert orderbook data",
			zap.String("exchange", ed.exchangeName),
			zap.String("pair", pair),
			zap.Error(err),
		)
	}
}

// orderbookPeriodically fetches order book data periodically for all subscribed pairs.
func (ed *exchangeData) orderbookPeriodically(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		pairsSubscribed := ed.subscribedPairs.Keys()
		if len(pairsSubscribed) != 0 {
			for _, pair := range pairsSubscribed {
				select {
				case <-ctx.Done():
					return
				default:
				}
				ed.orderbookDataFromExchange(ctx, pair)
				select {
				case <-ctx.Done():
					return
				case <-time.After(ed.rateLimiter.Interval()):
				}
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// findVolumeInOrderbookPeriodically searches for trading volumes periodically.
func (ed *exchangeData) findVolumeInOrderbookPeriodically(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		pairsSubscribed := ed.subscribedPairs.Keys()
		if len(pairsSubscribed) != 0 {
			for _, pair := range pairsSubscribed {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if !ed.orderbook.HasPair(pair) {
					continue
				}

				ed.searchVolumeForAllUsers(ctx, pair)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// searchVolumeForAllUsers searches volume in orderbook for all users for a given pair.
func (ed *exchangeData) searchVolumeForAllUsers(ctx context.Context, pair string) {
	userIDs, err := ed.user.UserIDs(ctx)
	if err != nil {
		ed.logger.Error("Failed to get user IDs", zap.Error(err))
		return
	}

	var wg sync.WaitGroup
	for _, userID := range userIDs {
		wg.Add(1)

		go func(uid int) {
			defer wg.Done()

			settings, err := ed.userSettings.AllByUserID(ctx, uid)
			if err != nil {
				ed.logger.Error("Failed to get user settings", zap.Int("userID", uid), zap.Error(err))
				return
			}

			for _, pairSettings := range settings {
				select {
				case <-ctx.Done():
					return
				default:
				}

				foundVolumes, err := ed.orderbook.SearchVolume(pair, ed.exchangeName, float64(pairSettings.ExactValue))
				if err != nil {
					ed.logger.Debug("Failed to search volume in orderbook",
						zap.String("exchange", ed.exchangeName),
						zap.String("pair", pair),
						zap.Int("userID", uid),
						zap.Float64("searchValue", float64(pairSettings.ExactValue)),
						zap.Error(err),
					)
					continue
				}

				for _, volume := range foundVolumes {
					ed.foundVolumes.UpsertFoundVolume(pairSettings, volume)
				}
			}
		}(userID)

		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}

	wg.Wait()
}

// setExchangePairsToStorages stores all pairs of an exchange into its concurrent storage.
func (ed *exchangeData) setExchangePairsToStorages(ctx context.Context, exchangePairsSlice []models.ExchangePairs) {
	for _, pairData := range exchangePairsSlice {
		ed.allPairs.Set(pairData.Pair, pairData)
	}

	var pairs []string
	for _, data := range exchangePairsSlice {
		pairs = append(pairs, data.Pair)
	}

	if err := ed.pair.AddBatch(ctx, ed.exchangeName, pairs); err != nil {
		ed.logger.Error(err)
	}
}

// ExchangeName returns the name of the exchange.
func (ed *exchangeData) ExchangeName() string {
	return ed.exchangeName
}

// AddPairToSubscribedPairs adds a trading pair to the set of subscribed pairs.
func (ed *exchangeData) AddPairToSubscribedPairs(pair string) {
	ed.subscribedPairs.Set(pair, true)
}

// ClearSubscribedPairsStorage clears the subscribed pairs storage.
func (ed *exchangeData) ClearSubscribedPairsStorage() {
	ed.subscribedPairs.Clear()
}

// DeletePairFromSubscribedPairs removes a specific trading pair from subscribed pairs.
func (ed *exchangeData) DeletePairFromSubscribedPairs(pair string) {
	ed.subscribedPairs.Remove(pair)
}
