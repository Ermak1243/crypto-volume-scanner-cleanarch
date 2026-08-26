package repository

import (
	"context"
	"cvs/internal/models"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// UserTable is the name of the users table in the database
const UserTable = "users"

// User implements CRUD operations for the users table
type User struct {
	db *sqlx.DB
}

// NewUser creates a new user repository instance
func NewUser(db *sqlx.DB) *User {
	return &User{db}
}

// InsertUser inserts a new user into the database and returns their identifier
func (u *User) InsertUser(ctx context.Context, usr models.User) (int, error) {
	const op = "repository.user.InsertUser"

	var clientID int
	query := fmt.Sprintf(`
		INSERT INTO %s (
			email, password, refresh_token, session_id
		) VALUES ($1, $2, $3, $4)
		RETURNING id`, UserTable)

	err := u.db.GetContext(ctx, &clientID, query,
		usr.Email, usr.Password, usr.RefreshToken, usr.SessionID)
	if err != nil {
		return 0, wrapDBError(op, err, "user")
	}

	return clientID, nil
}

// UpdatePassword updates the user password in the database
func (u *User) UpdatePassword(ctx context.Context, usr models.User) error {
	const op = "repository.user.UpdatePassword"
	// Update password and also refresh token and session_id to reflect
	// the new authentication state (tests expect session_id to change).
	query := fmt.Sprintf(`
		UPDATE %s
		SET password = $1, refresh_token = $2, session_id = $3
		WHERE id = $4`, UserTable)

	result, err := u.db.ExecContext(ctx, query, usr.Password, usr.RefreshToken, usr.SessionID, usr.ID)
	if err != nil {
		return wrapDBError(op, err, "user")
	}

	return CheckRowsAffected(op, result, "user", usr.ID)
}

// UpdateRefreshToken updates the user refresh token and session ID in the database
func (u *User) UpdateRefreshToken(ctx context.Context, usr models.User) error {
	const op = "repository.user.UpdateRefreshToken"

	query := fmt.Sprintf(`
		UPDATE %s
		SET refresh_token = $1, session_id = $2
		WHERE id = $3`, UserTable)

	result, err := u.db.ExecContext(ctx, query, usr.RefreshToken, usr.SessionID, usr.ID)
	if err != nil {
		return wrapDBError(op, err, "user")
	}

	return CheckRowsAffected(op, result, "user", usr.ID)
}

// ByUserID retrieves a user from the database by their identifier
func (u *User) ByUserID(ctx context.Context, userID int) (models.User, error) {
	const op = "repository.user.ByUserID"

	var usr models.User
	query := fmt.Sprintf(`SELECT id, session_id, email, password, refresh_token, created_at, updated_at FROM %s WHERE id = $1`, UserTable)

	err := u.db.GetContext(ctx, &usr, query, userID)
	if err != nil {
		return usr, wrapDBError(op, err, "user")
	}

	return usr, nil
}

// ByEmail retrieves a user from the database by their email address
func (u *User) ByEmail(ctx context.Context, email string) (models.User, error) {
	const op = "repository.user.ByEmail"

	var usr models.User
	query := fmt.Sprintf(`SELECT id, session_id, email, password, refresh_token, created_at, updated_at FROM %s WHERE email = $1`, UserTable)

	err := u.db.GetContext(ctx, &usr, query, email)
	if err != nil {
		return usr, wrapDBError(op, err, "user")
	}

	return usr, nil
}

// AllIDs retrieves all user identifiers from the database
func (u *User) AllIDs(ctx context.Context) ([]int, error) {
	const op = "repository.user.AllIDs"

	var ids []int
	query := fmt.Sprintf(`SELECT id FROM %s`, UserTable)

	err := u.db.SelectContext(ctx, &ids, query)
	if err != nil {
		return nil, wrapDBError(op, err, "user")
	}

	return ids, nil
}

// DeleteUser deletes a user from the database by their identifier
func (u *User) DeleteUser(ctx context.Context, clientID int) error {
	const op = "repository.user.DeleteUser"

	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, UserTable)

	result, err := u.db.ExecContext(ctx, query, clientID)
	if err != nil {
		return wrapDBError(op, err, "user")
	}

	return CheckRowsAffected(op, result, "user", clientID)
}
