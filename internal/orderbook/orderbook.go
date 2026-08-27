package orderbook

import (
	"cvs/internal/models"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	cmap "github.com/orcaman/concurrent-map/v2"
	"github.com/spf13/cast"
)

// Package-level error definitions
var (
	ErrPairNotFound   = errors.New("pair not found in orderbook")
	ErrEmptyOrderbook = errors.New("orderbook data is empty")
	ErrInvalidInput   = errors.New("invalid input data")
	ErrSearchNotFound = errors.New("search value not found")
)

// interfaceToKey converts an order element to a string key without fmt overhead.
// Production path: element is string (from JSON unmarshal).
// Test path: element may be float64.
func interfaceToKey(v interface{}) string {
	switch k := v.(type) {
	case string:
		return k
	case float64:
		return strconv.FormatFloat(k, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// OrderbookService is the interface that orderbook implementations must satisfy.
type OrderbookService interface {
	Upsert(pair string, asks, bids [][]interface{}) error
	HasPair(pair string) bool
	SearchVolume(pair, exchange string, search float64) ([]models.FoundVolume, error)
}

// Orderbook stores order book data for all trading pairs with thread-safe operations
type Orderbook struct {
	data  cmap.ConcurrentMap[string, *orderbookData] // Thread-safe map for storing orderbook data
	mutex sync.RWMutex                               // Mutex for protecting critical sections
}

// orderbookData holds the complete orderbook state for a single trading pair
type orderbookData struct {
	Pair               string
	asks               cmap.ConcurrentMap[string, interface{}]
	bids               cmap.ConcurrentMap[string, interface{}]
	asksSortedByVolume []models.FoundVolume
	bidsSortedByVolume []models.FoundVolume
	asksSortedByPrice  []models.FoundVolume
	bidsSortedByPrice  []models.FoundVolume
	lastUpdated        time.Time
}

// NewOrderbook creates and initializes a new orderbook instance
func NewOrderbook() *Orderbook {
	return &Orderbook{
		data: cmap.New[*orderbookData](),
	}
}

// Asks retrieves all ask orders for a given trading pair
func (o *Orderbook) Asks(pair string) (map[string]interface{}, error) {
	if pair == "" {
		return nil, ErrInvalidInput
	}

	data, exists := o.data.Get(pair)
	if !exists {
		return nil, ErrPairNotFound
	}

	return data.asks.Items(), nil
}

// Bids retrieves all bid orders for a given trading pair
func (o *Orderbook) Bids(pair string) (map[string]interface{}, error) {
	if pair == "" {
		return nil, ErrInvalidInput
	}

	data, exists := o.data.Get(pair)
	if !exists {
		return nil, ErrPairNotFound
	}

	return data.bids.Items(), nil
}

// Upsert updates or inserts ask and bid orders into the order book
func (o *Orderbook) Upsert(pair string, asks, bids [][]interface{}) error {
	if pair == "" {
		return ErrInvalidInput
	}

	if len(asks) == 0 && len(bids) == 0 {
		return ErrInvalidInput
	}

	// Validate input data before processing
	if err := o.validateOrderData(asks); err != nil {
		return fmt.Errorf("invalid asks data: %w", err)
	}
	if err := o.validateOrderData(bids); err != nil {
		return fmt.Errorf("invalid bids data: %w", err)
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()

	// Check if pair already exists to reuse cmap allocations
	existing, exists := o.data.Get(pair)

	// Initialize new orderbook data structure
	level2Data := &orderbookData{
		Pair:        pair,
		lastUpdated: time.Now(),
	}

	if exists {
		// Reuse existing maps: clear and refill to avoid allocation
		existing.asks.Clear()
		existing.bids.Clear()
		level2Data.asks = existing.asks
		level2Data.bids = existing.bids
	} else {
		level2Data.asks = cmap.New[interface{}]()
		level2Data.bids = cmap.New[interface{}]()
	}

	var wg sync.WaitGroup
	var asksErr, bidsErr error

	wg.Add(2)

	// Process asks concurrently
	go func() {
		defer wg.Done()
		var err error
		level2Data.asksSortedByPrice, level2Data.asksSortedByVolume, err = o.processOrderData(asks, level2Data.asks)
		if err != nil {
			asksErr = fmt.Errorf("failed to process asks: %w", err)
		}
	}()

	// Process bids concurrently
	go func() {
		defer wg.Done()
		var err error
		level2Data.bidsSortedByPrice, level2Data.bidsSortedByVolume, err = o.processOrderData(bids, level2Data.bids)
		if err != nil {
			bidsErr = fmt.Errorf("failed to process bids: %w", err)
		}
	}()

	wg.Wait()

	if asksErr != nil {
		return asksErr
	}
	if bidsErr != nil {
		return bidsErr
	}

	o.data.Set(pair, level2Data)
	return nil
}

// SearchVolume finds orders matching the specified search value
func (o *Orderbook) SearchVolume(pair, exchange string, search float64) ([]models.FoundVolume, error) {
	if pair == "" || exchange == "" {
		return nil, ErrInvalidInput
	}

	if search <= 0 {
		return nil, ErrInvalidInput
	}

	data, exists := o.data.Get(pair)
	if !exists {
		return nil, ErrPairNotFound
	}

	if len(data.asksSortedByVolume) == 0 && len(data.bidsSortedByVolume) == 0 {
		return nil, ErrEmptyOrderbook
	}

	type searchResult struct {
		volume models.FoundVolume
		err    error
	}

	resultChan := make(chan searchResult, 2)
	var wg sync.WaitGroup

	wg.Add(2)

	// Concurrently search in asks
	go func() {
		defer wg.Done()
		volume, err := o.searchInSide(pair, exchange, "asks", data.asksSortedByVolume, data.asksSortedByPrice, search)
		resultChan <- searchResult{volume: volume, err: err}
	}()

	// Concurrently search in bids
	go func() {
		defer wg.Done()
		volume, err := o.searchInSide(pair, exchange, "bids", data.bidsSortedByVolume, data.bidsSortedByPrice, search)
		resultChan <- searchResult{volume: volume, err: err}
	}()

	wg.Wait()
	close(resultChan)

	var volumes []models.FoundVolume
	for result := range resultChan {
		if result.err == nil && result.volume.Volume > 0 {
			volumes = append(volumes, result.volume)
		}
	}

	if len(volumes) == 0 {
		return nil, ErrSearchNotFound
	}

	return volumes, nil
}

// Pairs returns all trading pairs currently in the orderbook
func (o *Orderbook) Pairs() []string {
	return o.data.Keys()
}

// Clear removes all data from the orderbook
func (o *Orderbook) Clear() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.data.Clear()
}

// HasPair checks if a trading pair exists in the orderbook
func (o *Orderbook) HasPair(pair string) bool {
	return o.data.Has(pair)
}

// validateOrderData checks the structure and values of order data
func (o *Orderbook) validateOrderData(orders [][]interface{}) error {
	for i, order := range orders {
		if len(order) < 2 {
			return fmt.Errorf("order at index %d has insufficient data (expected at least 2 elements)", i)
		}

		// Validate price is positive float
		price, err := cast.ToFloat64E(order[0])
		if err != nil || price <= 0 {
			return fmt.Errorf("invalid price at index %d: %v", i, order[0])
		}

		// Validate volume is non-negative float
		volume, err := cast.ToFloat64E(order[1])
		if err != nil || volume < 0 {
			return fmt.Errorf("invalid volume at index %d: %v", i, order[1])
		}
	}
	return nil
}

// processOrderData converts raw order data into sorted slices and populates the provided map.
func (o *Orderbook) processOrderData(orders [][]interface{}, orderMap cmap.ConcurrentMap[string, interface{}]) ([]models.FoundVolume, []models.FoundVolume, error) {
	if len(orders) == 0 {
		return []models.FoundVolume{}, []models.FoundVolume{}, nil
	}

	volumes := make([]models.FoundVolume, 0, len(orders))

	// Convert and store order data
	for i, order := range orders {
		price := cast.ToFloat64(order[0])
		volume := cast.ToFloat64(order[1])

		priceStr := interfaceToKey(order[0])
		orderMap.Set(priceStr, order[1])

		volumes = append(volumes, models.FoundVolume{
			Index:  i,
			Price:  price,
			Volume: volume,
		})
	}

	// Optimized sorting based on dataset size
	sortedByPrice, sortedByVolume := o.efficientSort(volumes)

	return sortedByPrice, sortedByVolume, nil
}

// efficientSort creates two sorted copies of volumes: by price and by volume.
// Sorting is sequential — goroutine scheduling overhead exceeds benefit for 200-500 levels.
func (o *Orderbook) efficientSort(volumes []models.FoundVolume) ([]models.FoundVolume, []models.FoundVolume) {
	if len(volumes) <= 1 {
		return volumes, volumes
	}

	sortedByPrice := make([]models.FoundVolume, len(volumes))
	sortedByVolume := make([]models.FoundVolume, len(volumes))

	copy(sortedByPrice, volumes)
	copy(sortedByVolume, volumes)

	sort.Slice(sortedByPrice, func(i, j int) bool {
		return sortedByPrice[i].Price < sortedByPrice[j].Price
	})

	sort.Slice(sortedByVolume, func(i, j int) bool {
		return sortedByVolume[i].Volume < sortedByVolume[j].Volume
	})

	return sortedByPrice, sortedByVolume
}

// searchInSide searches for volumes in either asks or bids
func (o *Orderbook) searchInSide(pair, exchange, side string, volumeSorted, priceSorted []models.FoundVolume, search float64) (models.FoundVolume, error) {
	if len(volumeSorted) == 0 {
		return models.FoundVolume{}, ErrEmptyOrderbook
	}

	foundVolume := o.binarySearchVolume(volumeSorted, search)
	if foundVolume.Volume == 0 {
		return models.FoundVolume{}, ErrSearchNotFound
	}

	// Calculate percentage difference from best price
	var percentDistance float64
	if side == "asks" && len(priceSorted) > 0 {
		if foundVolume.Price > 0 {
			percentDistance = (foundVolume.Price - priceSorted[0].Price) / foundVolume.Price * 100
		}
	} else if side == "bids" && len(priceSorted) > 0 {
		lastIdx := len(priceSorted) - 1
		if priceSorted[lastIdx].Price > 0 {
			percentDistance = (priceSorted[lastIdx].Price - foundVolume.Price) / priceSorted[lastIdx].Price * 100
		}
	}

	// Enhance found volume with metadata
	foundVolume.Difference = percentDistance
	foundVolume.VolumeTimeFound = time.Now()
	foundVolume.Side = side
	foundVolume.Pair = pair
	foundVolume.Exchange = exchange

	return foundVolume, nil
}

// binarySearchVolume finds the closest volume match using binary search
func (o *Orderbook) binarySearchVolume(slice []models.FoundVolume, search float64) models.FoundVolume {
	if len(slice) == 0 {
		return models.FoundVolume{}
	}

	left, right := 0, len(slice)-1
	result := models.FoundVolume{}

	for left <= right {
		mid := (left + right) / 2
		if slice[mid].Volume >= search {
			result = slice[mid]
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return result
}
