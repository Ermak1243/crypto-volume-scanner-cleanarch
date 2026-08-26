package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

// Config aggregates all configuration settings needed by the application.
type Config struct {
	PG                   Postgres      `env-prefix:"POSTGRES_"`
	Logger               Logger        `env-prefix:"LOGGER_"`
	PasetoKey            string        `env:"PASETO_SYMMETRIC_KEY" env-required:"true"`
	ContextTimeout       time.Duration `env:"CONTEXT_TIMEOUT" env-default:"5s"`
	AccessTokenLifetime  time.Duration `env:"ACCESS_TOKEN_LIFETIME" env-default:"20h"`
	RefreshTokenLifetime time.Duration `env:"REFRESH_TOKEN_LIFETIME" env-default:"1200h"`
	ServerPort           string        `env:"SERVER_PORT" env-default:"8000"`
	ServerMode           string        `env:"SERVER_MODE" env-default:"dev"`
	CORSAllowedOrigins   string        `env:"CORS_ALLOWED_ORIGINS" env-default:"*"`
}

// New creates a new configuration instance using a hybrid File-to-Env strategy:
// if the file exists it is parsed, otherwise the OS environment is read.
func New() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
