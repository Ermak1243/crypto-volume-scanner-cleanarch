package service

import (
	"context"
	"cvs/internal/models"
	"time"
)

// ExchangeRepository defines the contract for interacting with exchanges in the data store
type ExchangeRepository interface {
	Add(ctx context.Context, exchange models.Exchange) (int, error)
	ByExchangeID(ctx context.Context, exchangeID int) (models.Exchange, error)
	ByName(ctx context.Context, name string) (models.Exchange, error)
	All(ctx context.Context) ([]models.Exchange, error)
	UpdateExchange(ctx context.Context, exchange models.Exchange) error
	DeleteExchange(ctx context.Context, exchangeID int) error
}

// Exchange implements the business logic for working with exchanges
type Exchange struct {
	repo           ExchangeRepository
	contextTimeout time.Duration
}

// NewExchange creates a new exchange service instance
func NewExchange(repo ExchangeRepository, timeout time.Duration) *Exchange {
	return &Exchange{
		repo:           repo,
		contextTimeout: timeout,
	}
}

// Add adds a new exchange and returns its identifier
func (e *Exchange) Add(ctx context.Context, ex models.Exchange) (int, error) {
	if ex.Name == "" {
		return 0, ErrExchangeNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	id, err := e.repo.Add(ctx, ex)
	if err != nil {
		return 0, MapExchangeRepositoryError(err)
	}

	return id, nil
}

// ByExchangeID returns an exchange by its identifier
func (e *Exchange) ByExchangeID(ctx context.Context, exchangeID int) (models.Exchange, error) {
	if exchangeID < 1 {
		return models.Exchange{}, ErrExchangeIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	exchange, err := e.repo.ByExchangeID(ctx, exchangeID)
	if err != nil {
		return models.Exchange{}, MapExchangeRepositoryError(err)
	}

	return exchange, nil
}

// ByName returns an exchange by its name
func (e *Exchange) ByName(ctx context.Context, name string) (models.Exchange, error) {
	if name == "" {
		return models.Exchange{}, ErrExchangeNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	exchange, err := e.repo.ByName(ctx, name)
	if err != nil {
		return models.Exchange{}, MapExchangeRepositoryError(err)
	}

	return exchange, nil
}

// All returns a list of all exchanges
func (e *Exchange) All(ctx context.Context) ([]models.Exchange, error) {
	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	exchanges, err := e.repo.All(ctx)
	if err != nil {
		return nil, MapExchangeRepositoryError(err)
	}

	return exchanges, nil
}

// UpdateExchange updates the exchange data
func (e *Exchange) UpdateExchange(ctx context.Context, ex models.Exchange) error {
	if ex.ID < 1 {
		return ErrExchangeIdBelowOne
	}
	if ex.Name == "" {
		return ErrExchangeNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	if err := e.repo.UpdateExchange(ctx, ex); err != nil {
		return MapExchangeRepositoryError(err)
	}

	return nil
}

// DeleteExchange deletes an exchange by its identifier
func (e *Exchange) DeleteExchange(ctx context.Context, exchangeID int) error {
	if exchangeID < 1 {
		return ErrExchangeIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, e.contextTimeout)
	defer cancel()

	if err := e.repo.DeleteExchange(ctx, exchangeID); err != nil {
		return MapExchangeRepositoryError(err)
	}

	return nil
}
