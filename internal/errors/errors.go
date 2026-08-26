package errors

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// Sentinel errors for common database operations
var (
	// ErrNotFound indicates the requested entity was not found
	ErrNotFound = errors.New("not found")

	// ErrAlreadyExists indicates the entity already exists (unique constraint violation)
	ErrAlreadyExists = errors.New("already exists")

	// ErrForeignKeyViolation indicates a foreign key constraint violation
	ErrForeignKeyViolation = errors.New("foreign key violation")

	// ErrInvalidInput indicates invalid input data
	ErrInvalidInput = errors.New("invalid input")

	// ErrInternal indicates an internal server error
	ErrInternal = errors.New("internal error")
)

// PostgreSQL error codes
const (
	// UniqueViolation is the PostgreSQL error code for unique constraint violations
	UniqueViolation = "23505"
	// ForeignKeyViolation is the PostgreSQL error code for foreign key violations
	ForeignKeyViolationCode = "23503"
)

// AppError is the application error type with additional context
type AppError struct {
	Err     error  // underlying error
	Message string // user-facing message
	Code    string // application error code
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

// Unwrap implements the errors.Unwrap interface
func (e *AppError) Unwrap() error {
	return e.Err
}

// Is implements the errors.Is interface for comparing error chains
func (e *AppError) Is(target error) bool {
	return errors.Is(e.Err, target)
}

// New creates a new AppError with the given error and message
func New(err error, message string) *AppError {
	return &AppError{
		Err:     err,
		Message: message,
	}
}

// WrapDBError classifies a database error and returns an appropriate AppError
// It checks for sql.ErrNoRows, pq.Error for unique violations and foreign key violations
func WrapDBError(err error, entity string) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w", entity, ErrNotFound)
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case UniqueViolation:
			return fmt.Errorf("%s: %w", entity, ErrAlreadyExists)
		case ForeignKeyViolationCode:
			return fmt.Errorf("%s: %w", entity, ErrForeignKeyViolation)
		}
	}

	return fmt.Errorf("%s: %w", entity, ErrInternal)
}

// WrapWithOp wraps an error with operation context
func WrapWithOp(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

// NotFound creates a not found error for the given entity and identifier
func NotFound(entity string, id interface{}) error {
	return fmt.Errorf("%s not found (id: %v): %w", entity, id, ErrNotFound)
}

// AlreadyExists creates an already exists error for the given entity
func AlreadyExists(entity string) error {
	return fmt.Errorf("%s already exists: %w", entity, ErrAlreadyExists)
}

// ForeignKeyViolationError creates a foreign key violation error
func ForeignKeyViolationError(entity string) error {
	return fmt.Errorf("%s foreign key violation: %w", entity, ErrForeignKeyViolation)
}

// InvalidInput creates an invalid input error
func InvalidInput(message string) error {
	return fmt.Errorf("%s: %w", message, ErrInvalidInput)
}

// Internal creates an internal error
func Internal(message string) error {
	return fmt.Errorf("%s: %w", message, ErrInternal)
}
