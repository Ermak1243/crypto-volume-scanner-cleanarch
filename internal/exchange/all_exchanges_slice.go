package exchange

import (
	"errors"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// AllExchanges manages multiple exchange instances with thread-safe storage.
type AllExchanges struct {
	exchanges cmap.ConcurrentMap[string, Exchange]
}

// NewAllExchanges creates a new instance of AllExchanges.
func NewAllExchanges() *AllExchanges {
	return &AllExchanges{
		exchanges: cmap.New[Exchange](),
	}
}

// Add adds a new exchange to the storage.
func (ae *AllExchanges) Add(exchange Exchange) error {
	if exchange == nil {
		return errors.New("exchange is nil")
	}
	name := exchange.ExchangeName()
	if name == "" {
		return errors.New("exchange name is empty")
	}
	ae.exchanges.Set(name, exchange)
	return nil
}

// Get retrieves an exchange by its name from the storage.
func (ae *AllExchanges) Get(exchangeName string) Exchange {
	if exchangeName == "" {
		return nil
	}
	exchange, exists := ae.exchanges.Get(exchangeName)
	if !exists {
		return nil
	}
	return exchange
}

// All retrieves all exchanges stored in the concurrent map.
func (ae *AllExchanges) All() []Exchange {
	var exchanges []Exchange
	for _, exchange := range ae.exchanges.Items() {
		exchanges = append(exchanges, exchange)
	}
	return exchanges
}

// ByNames retrieves multiple exchanges by their names.
func (ae *AllExchanges) ByNames(names []string) []Exchange {
	var exchanges []Exchange
	for _, name := range names {
		if exchange := ae.Get(name); exchange != nil {
			exchanges = append(exchanges, exchange)
		}
	}
	return exchanges
}

// Count returns the number of exchanges in storage.
func (ae *AllExchanges) Count() int {
	return ae.exchanges.Count()
}

// Remove removes an exchange from storage by name.
func (ae *AllExchanges) Remove(exchangeName string) bool {
	if exchangeName == "" {
		return false
	}
	if ae.exchanges.Has(exchangeName) {
		ae.exchanges.Remove(exchangeName)
		return true
	}
	return false
}
