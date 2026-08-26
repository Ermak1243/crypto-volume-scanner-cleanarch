package service

import (
	"context"
	"cvs/internal/models"
	"time"
)

// PairRepository defines the contract for interacting with trading pairs in the data store
type PairRepository interface {
	Add(ctx context.Context, pairName string) (int, error)
	AddBatch(ctx context.Context, exchangeName string, pairNames []string) error
	ByPairID(ctx context.Context, pairID int) (models.Pair, error)
	ByName(ctx context.Context, name string) (models.Pair, error)
	All(ctx context.Context) ([]models.Pair, error)
	UpdatePair(ctx context.Context, pair models.Pair) error
	DeletePair(ctx context.Context, pairID int) error
}

// Pair implements the business logic for working with trading pairs
type Pair struct {
	repo           PairRepository
	contextTimeout time.Duration
}

// NewPair creates a new trading pair service instance
func NewPair(repo PairRepository, timeout time.Duration) *Pair {
	return &Pair{
		repo:           repo,
		contextTimeout: timeout,
	}
}

// Add adds a new trading pair and returns its identifier
func (p *Pair) Add(ctx context.Context, pairName string) (int, error) {
	if pairName == "" {
		return 0, ErrPairNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	id, err := p.repo.Add(ctx, pairName)
	if err != nil {
		return 0, MapPairRepositoryError(err)
	}

	return id, nil
}

// AddBatch adds multiple trading pairs for the specified exchange
func (p *Pair) AddBatch(ctx context.Context, exchangeName string, pairNames []string) error {
	if exchangeName == "" {
		return ErrExchangeNameIsEmpty
	}
	if len(pairNames) == 0 {
		return ErrPairsSliceIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	if err := p.repo.AddBatch(ctx, exchangeName, pairNames); err != nil {
		return MapPairRepositoryError(err)
	}

	return nil
}

// ByPairID returns a trading pair by its identifier
func (p *Pair) ByPairID(ctx context.Context, pairID int) (models.Pair, error) {
	if pairID < 1 {
		return models.Pair{}, ErrPairIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	pair, err := p.repo.ByPairID(ctx, pairID)
	if err != nil {
		return models.Pair{}, MapPairRepositoryError(err)
	}

	return pair, nil
}

// ByName returns a trading pair by its name
func (p *Pair) ByName(ctx context.Context, name string) (models.Pair, error) {
	if name == "" {
		return models.Pair{}, ErrPairNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	pair, err := p.repo.ByName(ctx, name)
	if err != nil {
		return models.Pair{}, MapPairRepositoryError(err)
	}

	return pair, nil
}

// All returns a list of all trading pairs
func (p *Pair) All(ctx context.Context) ([]models.Pair, error) {
	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	pairs, err := p.repo.All(ctx)
	if err != nil {
		return nil, MapPairRepositoryError(err)
	}

	return pairs, nil
}

// UpdatePair updates the trading pair data
func (p *Pair) UpdatePair(ctx context.Context, pr models.Pair) error {
	if pr.ID < 1 {
		return ErrPairIdBelowOne
	}
	if pr.Name == "" {
		return ErrPairNameIsEmpty
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	if err := p.repo.UpdatePair(ctx, pr); err != nil {
		return MapPairRepositoryError(err)
	}

	return nil
}

// DeletePair deletes a trading pair by its identifier
func (p *Pair) DeletePair(ctx context.Context, pairID int) error {
	if pairID < 1 {
		return ErrPairIdBelowOne
	}

	ctx, cancel := context.WithTimeout(ctx, p.contextTimeout)
	defer cancel()

	if err := p.repo.DeletePair(ctx, pairID); err != nil {
		return MapPairRepositoryError(err)
	}

	return nil
}
