package repository

import (
	"context"
	"cvs/internal/models"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// UserSettingsTable is the name of the user settings table in the database
const UserSettingsTable = "user_settings"

// UserSettings implements CRUD operations for user settings in the database
type UserSettings struct {
	db *sqlx.DB
}

// NewUserSettings creates a new user settings repository instance
func NewUserSettings(db *sqlx.DB) *UserSettings {
	return &UserSettings{db}
}

// Add inserts a new user setting into the database.
// It first verifies that the exchange and pair exist, then inserts the record.
func (us *UserSettings) Add(ctx context.Context, settingData models.UserSettings) error {
	const op = "repository.userSettings.Add"

	// Retrieve exchange and pair IDs
	var exchangeID, pairID int
	checkQuery := fmt.Sprintf(`
		SELECT e.id, p.id
		FROM %s e, %s p
		WHERE e.name = $1 AND p.name = $2
	`, ExchangesTable, PairsTable)

	err := us.db.QueryRowxContext(ctx, checkQuery, settingData.ExchangeName, settingData.PairName).
		Scan(&exchangeID, &pairID)
	if err != nil {
		return wrapDBError(op, err, "user setting")
	}

	// Insert the setting with resolved IDs
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (user_id, exchange_id, pair_id, exact_value)
		VALUES ($1, $2, $3, $4)
	`, UserSettingsTable)

	_, err = us.db.ExecContext(ctx, insertQuery, settingData.UserID, exchangeID, pairID, settingData.ExactValue)
	return wrapDBError(op, err, "user setting")
}

// UpdateExactValue updates the target volume value for the specified user pair on the exchange.
// It uses explicit IDs to avoid NULL issues.
func (us *UserSettings) UpdateExactValue(ctx context.Context, userID, exactValue int, exchangeName, pairName string) error {
	const op = "repository.userSettings.UpdateExactValue"

	// Retrieve exchange and pair IDs
	var exchangeID, pairID int
	checkQuery := fmt.Sprintf(`
		SELECT e.id, p.id
		FROM %s e, %s p
		WHERE e.name = $1 AND p.name = $2
	`, ExchangesTable, PairsTable)

	err := us.db.QueryRowxContext(ctx, checkQuery, exchangeName, pairName).
		Scan(&exchangeID, &pairID)
	if err != nil {
		return wrapDBError(op, err, "user setting")
	}

	// Update by explicit IDs
	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET exact_value = $1
		WHERE user_id = $2 AND exchange_id = $3 AND pair_id = $4
	`, UserSettingsTable)

	result, err := us.db.ExecContext(ctx, updateQuery, exactValue, userID, exchangeID, pairID)
	if err != nil {
		return wrapDBError(op, err, "user setting")
	}

	return CheckRowsAffected(op, result, "user setting",
		fmt.Sprintf("user:%d, exchange:%s, pair:%s", userID, exchangeName, pairName))
}

// AllByUserID retrieves all user settings by their identifier with JOINs to exchanges and pairs.
func (us *UserSettings) AllByUserID(ctx context.Context, userID int) ([]models.UserSettings, error) {
	const op = "repository.userSettings.AllByUserID"

	var settings []models.UserSettings
	query := fmt.Sprintf(`
		SELECT us.id, us.user_id, us.exchange_id, us.pair_id, us.exact_value,
		       e.name as exchange_name, p.name as pair_name
		FROM %s us
		JOIN %s e ON us.exchange_id = e.id
		JOIN %s p ON us.pair_id = p.id
		WHERE us.user_id = $1
	`, UserSettingsTable, ExchangesTable, PairsTable)

	err := us.db.SelectContext(ctx, &settings, query, userID)
	return settings, wrapDBError(op, err, "user setting")
}

// SubscribedPairsByExchange retrieves a list of unique subscribed pairs for the specified exchange.
func (us *UserSettings) SubscribedPairsByExchange(ctx context.Context, exchangeName string) ([]string, error) {
	const op = "repository.userSettings.SubscribedPairsByExchange"

	var pairs []string
	query := fmt.Sprintf(`
		SELECT DISTINCT p.name
		FROM %s us
		JOIN %s e ON us.exchange_id = e.id
		JOIN %s p ON us.pair_id = p.id
		WHERE e.name = $1
	`, UserSettingsTable, ExchangesTable, PairsTable)

	err := us.db.SelectContext(ctx, &pairs, query, exchangeName)
	return pairs, wrapDBError(op, err, "user setting")
}

// ByExchangeAndPair retrieves all user settings for the specified exchange and pair.
func (us *UserSettings) ByExchangeAndPair(ctx context.Context, exchangeID int, pairID int) ([]models.UserSettings, error) {
	const op = "repository.userSettings.ByExchangeAndPair"

	var settings []models.UserSettings
	query := fmt.Sprintf(`
		SELECT us.id, us.user_id, us.exchange_id, us.pair_id, us.exact_value,
		       e.name as exchange_name, p.name as pair_name
		FROM %s us
		JOIN %s e ON us.exchange_id = e.id
		JOIN %s p ON us.pair_id = p.id
		WHERE us.exchange_id = $1 AND us.pair_id = $2
	`, UserSettingsTable, ExchangesTable, PairsTable)

	err := us.db.SelectContext(ctx, &settings, query, exchangeID, pairID)
	return settings, wrapDBError(op, err, "user setting")
}

// DeleteSetting deletes the user setting for the specified pair.
// It uses an explicit SELECT to get the pair ID before deletion.
func (us *UserSettings) DeleteSetting(ctx context.Context, userID int, pairName string) error {
	const op = "repository.userSettings.DeleteSetting"

	// Retrieve pair ID by name
	var pairID int
	checkQuery := fmt.Sprintf(`SELECT id FROM %s WHERE name = $1`, PairsTable)
	err := us.db.GetContext(ctx, &pairID, checkQuery, pairName)
	if err != nil {
		return wrapDBError(op, err, "pair")
	}

	// Delete by user ID and pair ID
	deleteQuery := fmt.Sprintf(`
		DELETE FROM %s
		WHERE user_id = $1 AND pair_id = $2
	`, UserSettingsTable)

	result, err := us.db.ExecContext(ctx, deleteQuery, userID, pairID)
	if err != nil {
		return wrapDBError(op, err, "user setting")
	}

	return CheckRowsAffected(op, result, "user setting",
		fmt.Sprintf("user:%d, pair:%s", userID, pairName))
}
