package repository

import (
	"cvs/internal/config"
	"cvs/internal/database/postgres"
	"cvs/internal/models"
	"cvs/internal/repository"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testDB   *sqlx.DB
	testOnce sync.Once
)

func InitTestDB() *sqlx.DB {
	testOnce.Do(func() {
		_ = godotenv.Load("../../../tests.env")
		cfg, err := config.New()
		if err != nil {
			panic(err)
		}
		pg, err := postgres.New(cfg.PG)
		if err != nil {
			panic(err)
		}
		testDB = pg.SQLX()

		migration, err := os.ReadFile("../../../migrations/000001_init.up.sql")
		if err != nil {
			panic(fmt.Sprintf("failed to read migration file: %v", err))
		}
		if _, err := testDB.Exec(string(migration)); err != nil {
			// Some test runs may reapply migrations against the same DB.
			// If index/table already exists, ignore and continue.
			if strings.Contains(err.Error(), "already exists") {
				return
			}
			panic(fmt.Sprintf("failed to run migration: %v", err))
		}
	})

	return testDB
}

func CleanupTestData(t *testing.T, db *sqlx.DB) {
	t.Helper()
	db.Exec("DELETE FROM user_settings WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'test%')")
	db.Exec("DELETE FROM exchange_pairs WHERE exchange_id IN (SELECT id FROM exchanges WHERE name LIKE 'test%') OR pair_id IN (SELECT id FROM pairs WHERE name LIKE 'test%')")
	db.Exec("DELETE FROM users WHERE email LIKE 'test%'")
	db.Exec("DELETE FROM exchanges WHERE name LIKE 'test%'")
	db.Exec("DELETE FROM pairs WHERE name LIKE 'test%'")
}

func GetTestDB(t *testing.T) (*sqlx.DB, func()) {
	t.Helper()
	db := InitTestDB()
	return db, func() { CleanupTestData(t, db) }
}

func CreateTestUser(t *testing.T) models.User {
	t.Helper()
	testName := strings.ReplaceAll(t.Name(), "/", "_")
	return models.User{
		Email:        fmt.Sprintf("test_%s_%d@example.com", testName, time.Now().UnixNano()),
		Password:     []byte("hashedpassword123"),
		RefreshToken: []byte("refreshtoken123"),
		SessionID:    12345,
	}
}

func CreateTestExchange(t *testing.T) models.Exchange {
	t.Helper()
	testName := strings.ReplaceAll(t.Name(), "/", "_")
	return models.Exchange{
		Name: fmt.Sprintf("test_%s_%d", testName, time.Now().UnixNano()),
	}
}

func CreateTestPair(t *testing.T) models.Pair {
	t.Helper()
	testName := strings.ReplaceAll(t.Name(), "/", "_")
	return models.Pair{
		Name: fmt.Sprintf("test_%s_%d", testName, time.Now().UnixNano()),
	}
}

func TestCheckRowsAffected(t *testing.T) {
	t.Run("success - rows affected", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()

		mock.ExpectExec("UPDATE").WillReturnResult(sqlmock.NewResult(0, 1))
		result, err := db.Exec("UPDATE")
		require.NoError(t, err)

		err = repository.CheckRowsAffected("test", result, "user", 123)
		assert.NoError(t, err)
	})

	t.Run("error - rows affected failed", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()

		mock.ExpectExec("UPDATE").WillReturnResult(sqlmock.NewErrorResult(errors.New("db error")))
		result, err := db.Exec("UPDATE")
		require.NoError(t, err)

		err = repository.CheckRowsAffected("test", result, "user", 123)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get rows affected")
	})

	t.Run("error - no rows affected", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()

		mock.ExpectExec("UPDATE").WillReturnResult(sqlmock.NewResult(0, 0))
		result, err := db.Exec("UPDATE")
		require.NoError(t, err)

		err = repository.CheckRowsAffected("test", result, "user", 123)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user not found (id: 123)")
	})
}

func TestConstants(t *testing.T) {
	t.Run("table names are defined", func(t *testing.T) {
		assert.Equal(t, "users", repository.UserTable)
		assert.Equal(t, "exchanges", repository.ExchangesTable)
		assert.Equal(t, "pairs", repository.PairsTable)
		assert.Equal(t, "exchange_pairs", repository.ExchangePairsTable)
		assert.Equal(t, "user_settings", repository.UserSettingsTable)
	})
}
