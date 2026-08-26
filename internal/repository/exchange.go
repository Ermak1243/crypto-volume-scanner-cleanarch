package repository

import (
	"context"
	"cvs/internal/models"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// ExchangesTable is the name of the exchanges table in the database
const ExchangesTable = "exchanges"

// Exchange implements CRUD operations for the exchanges table
type Exchange struct {
	db *sqlx.DB
}

// NewExchange creates a new exchange repository instance
func NewExchange(db *sqlx.DB) *Exchange {
	return &Exchange{db}
}

// Add inserts a new exchange into the database, returns its ID if the exchange already exists
func (e *Exchange) Add(ctx context.Context, ex models.Exchange) (int, error) {
	const op = "repository.exchange.Add"

	var exchangeID int
	query := fmt.Sprintf(`
       INSERT INTO %s (name)
       VALUES ($1)
       ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
       RETURNING id`, ExchangesTable)

	err := e.db.GetContext(ctx, &exchangeID, query, ex.Name)
	if err != nil {
		return 0, wrapDBError(op, err, "exchange")
	}

	return exchangeID, nil
}

// ByExchangeID retrieves an exchange from the database by its identifier
func (e *Exchange) ByExchangeID(ctx context.Context, exchangeID int) (models.Exchange, error) {
	const op = "repository.exchange.ByExchangeID"

	var ex models.Exchange
	query := fmt.Sprintf(`SELECT id, name FROM %s WHERE id = $1`, ExchangesTable)

	err := e.db.GetContext(ctx, &ex, query, exchangeID)
	if err != nil {
		return ex, wrapDBError(op, err, "exchange")
	}

	return ex, nil
}

// ByName retrieves an exchange from the database by its name
func (e *Exchange) ByName(ctx context.Context, name string) (models.Exchange, error) {
	const op = "repository.exchange.ByName"

	var ex models.Exchange
	query := fmt.Sprintf(`SELECT id, name FROM %s WHERE name = $1`, ExchangesTable)

	err := e.db.GetContext(ctx, &ex, query, name)
	if err != nil {
		return ex, wrapDBError(op, err, "exchange")
	}

	return ex, nil
}

// All retrieves all exchanges from the database sorted by name
func (e *Exchange) All(ctx context.Context) ([]models.Exchange, error) {
	const op = "repository.exchange.All"

	var exchanges []models.Exchange
	query := fmt.Sprintf(`SELECT id, name FROM %s ORDER BY name`, ExchangesTable)

	err := e.db.SelectContext(ctx, &exchanges, query)
	if err != nil {
		return nil, wrapDBError(op, err, "exchange")
	}

	return exchanges, nil
}

// UpdateExchange updates the exchange name in the database
func (e *Exchange) UpdateExchange(ctx context.Context, ex models.Exchange) error {
	const op = "repository.exchange.UpdateExchange"

	query := fmt.Sprintf(`
		UPDATE %s
		SET name = $1
		WHERE id = $2`, ExchangesTable)

	result, err := e.db.ExecContext(ctx, query, ex.Name, ex.ID)
	if err != nil {
		return wrapDBError(op, err, "exchange")
	}

	return CheckRowsAffected(op, result, "exchange", ex.ID)
}

// DeleteExchange deletes an exchange from the database by its identifier
func (e *Exchange) DeleteExchange(ctx context.Context, exchangeID int) error {
	const op = "repository.exchange.DeleteExchange"

	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, ExchangesTable)

	result, err := e.db.ExecContext(ctx, query, exchangeID)
	if err != nil {
		return wrapDBError(op, err, "exchange")
	}

	return CheckRowsAffected(op, result, "exchange", exchangeID)
}
