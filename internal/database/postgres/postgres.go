package postgres

import (
	"fmt"
	"net/url"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"cvs/internal/config"
)

// DB encapsulates the PostgreSQL connection pool.
type DB struct {
	db *sqlx.DB
}

// New creates a connection to PostgreSQL using the provided configuration.
func New(cfg config.Postgres) (*DB, error) {
	userInfo := url.UserPassword(cfg.UserName, cfg.Password).String()

	dsn := fmt.Sprintf("postgres://%s@%s:%s/%s?sslmode=%s",
		userInfo, cfg.Host, cfg.Port, cfg.DbName, cfg.SslMode)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return &DB{db: db}, nil
}

// SQLX returns the underlying *sqlx.DB for use in repositories.
func (db *DB) SQLX() *sqlx.DB {
	return db.db
}

// Close closes the connection pool.
func (db *DB) Close() error {
	return db.db.Close()
}
