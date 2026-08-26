package repository

import (
	"context"
	"cvs/internal/models"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// PairsTable is the name of the trading pairs table in the database
// ExchangePairsTable is the name of the exchange-pairs relationship table in the database
const (
	PairsTable         = "pairs"
	ExchangePairsTable = "exchange_pairs"
)

// Pair implements CRUD operations for trading pairs and their relationships with exchanges
type Pair struct {
	db *sqlx.DB
}

// NewPair creates a new trading pair repository instance
func NewPair(db *sqlx.DB) *Pair {
	return &Pair{db}
}

// Add inserts a new trading pair into the database and returns its identifier
func (p *Pair) Add(ctx context.Context, pairName string) (int, error) {
	const op = "repository.pair.Add"

	var pairID int
	query := fmt.Sprintf(`
		INSERT INTO %s (name)
		VALUES ($1)
		RETURNING id`, PairsTable)

	err := p.db.GetContext(ctx, &pairID, query, pairName)
	if err != nil {
		return 0, wrapDBError(op, err, "pair")
	}

	return pairID, nil
}

// AddBatch inserts multiple trading pairs for the specified exchange within a single transaction
func (p *Pair) AddBatch(ctx context.Context, exchangeName string, pairNames []string) error {
	const op = "repository.pair.AddBatch"

	if len(pairNames) == 0 {
		return nil
	}

	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		return wrapDBError(op, err, "pair")
	}
	defer tx.Rollback()

	insertPairsQuery := fmt.Sprintf(`
		INSERT INTO %s (name)
		SELECT UNNEST($1::text[])
		ON CONFLICT (name) DO NOTHING`, PairsTable)

	_, err = tx.ExecContext(ctx, insertPairsQuery, pq.Array(pairNames))
	if err != nil {
		return wrapDBError(op, err, "pair")
	}

	insertRelationshipsQuery := fmt.Sprintf(`
		INSERT INTO %s (exchange_id, pair_id)
		SELECT e.id, p.id
		FROM %s e
		CROSS JOIN UNNEST($1::text[]) AS pair_name
		JOIN %s p ON p.name = pair_name
		WHERE e.name = $2
		ON CONFLICT (exchange_id, pair_id) DO NOTHING
	`, ExchangePairsTable, ExchangesTable, PairsTable)

	_, err = tx.ExecContext(ctx, insertRelationshipsQuery, pq.Array(pairNames), exchangeName)
	if err != nil {
		return wrapDBError(op, err, "pair")
	}

	if err = tx.Commit(); err != nil {
		return wrapDBError(op, err, "pair")
	}

	return nil
}

// ByPairID retrieves a trading pair from the database by its identifier
func (p *Pair) ByPairID(ctx context.Context, pairID int) (models.Pair, error) {
	const op = "repository.pair.ByPairID"

	var pr models.Pair
	query := fmt.Sprintf(`SELECT id, name FROM %s WHERE id = $1`, PairsTable)

	err := p.db.GetContext(ctx, &pr, query, pairID)
	if err != nil {
		return pr, wrapDBError(op, err, "pair")
	}

	return pr, nil
}

// ByName retrieves a trading pair from the database by its name
func (p *Pair) ByName(ctx context.Context, name string) (models.Pair, error) {
	const op = "repository.pair.ByName"

	var pr models.Pair
	query := fmt.Sprintf(`SELECT id, name FROM %s WHERE name = $1`, PairsTable)

	err := p.db.GetContext(ctx, &pr, query, name)
	if err != nil {
		return pr, wrapDBError(op, err, "pair")
	}

	return pr, nil
}

// All retrieves all trading pairs from the database sorted by name
func (p *Pair) All(ctx context.Context) ([]models.Pair, error) {
	const op = "repository.pair.All"

	var pairs []models.Pair
	query := fmt.Sprintf(`SELECT id, name FROM %s ORDER BY name`, PairsTable)

	err := p.db.SelectContext(ctx, &pairs, query)
	if err != nil {
		return nil, wrapDBError(op, err, "pair")
	}

	return pairs, nil
}

// UpdatePair updates the trading pair name in the database
func (p *Pair) UpdatePair(ctx context.Context, pr models.Pair) error {
	const op = "repository.pair.UpdatePair"

	query := fmt.Sprintf(`
		UPDATE %s
		SET name = $1
		WHERE id = $2`, PairsTable)

	result, err := p.db.ExecContext(ctx, query, pr.Name, pr.ID)
	if err != nil {
		return wrapDBError(op, err, "pair")
	}

	return CheckRowsAffected(op, result, "pair", pr.ID)
}

// DeletePair deletes a trading pair from the database by its identifier
func (p *Pair) DeletePair(ctx context.Context, pairID int) error {
	const op = "repository.pair.DeletePair"

	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, PairsTable)

	result, err := p.db.ExecContext(ctx, query, pairID)
	if err != nil {
		return wrapDBError(op, err, "pair")
	}

	return CheckRowsAffected(op, result, "pair", pairID)
}
