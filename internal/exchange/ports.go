package exchange

import (
	"context"
	"net/http"

	"cvs/internal/models"
)

type userIDLister interface {
	UserIDs(ctx context.Context) ([]int, error)
}

type userSettingsLister interface {
	SubscribedPairsByExchange(ctx context.Context, exchangeName string) ([]string, error)
	AllByUserID(ctx context.Context, userID int) ([]models.UserSettings, error)
}

type exchangeRegistrar interface {
	Add(ctx context.Context, exchange models.Exchange) (int, error)
}

type pairBatchAdder interface {
	AddBatch(ctx context.Context, exchangeName string, pairNames []string) error
}

type foundVolumeWriter interface {
	UpsertFoundVolume(settings models.UserSettings, volume models.FoundVolume)
}

type httpClient interface {
	Get(ctx context.Context, url string) (*http.Response, error)
}

// OrderbookService defines the contract for orderbook operations needed by the exchange package.
type OrderbookService interface {
	Upsert(pair string, asks, bids [][]interface{}) error
	HasPair(pair string) bool
	SearchVolume(pair, exchange string, search float64) ([]models.FoundVolume, error)
}

// OrderbookFactory creates orderbook instances (DIP: concrete type injected from outside).
type OrderbookFactory func() OrderbookService
