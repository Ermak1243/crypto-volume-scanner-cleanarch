package repository

import (
	"database/sql"
	"fmt"

	appErr "cvs/internal/errors"
)

// wrapErr wraps an error with operation context
func wrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

// wrapDBError classifies a database error and wraps it with operation context
func wrapDBError(op string, err error, entity string) error {
	if err == nil {
		return nil
	}

	classified := appErr.WrapDBError(err, entity)
	return fmt.Errorf("%s: %w", op, classified)
}

// wrapRowsAffectedErr handles RowsAffected errors
func wrapRowsAffectedErr(op string, err error) error {
	return wrapErr(op, fmt.Errorf("failed to get rows affected: %w", err))
}

// CheckRowsAffected checks whether at least one row was affected by the operation
// If no rows were affected, returns a not found error
func CheckRowsAffected(op string, result sql.Result, entity string, id interface{}) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return wrapRowsAffectedErr(op, err)
	}
	if rowsAffected <= 0 {
		return wrapErr(op, appErr.NotFound(entity, id))
	}

	return nil
}
