package config

type Postgres struct {
	Host     string `env:"HOST" env-required:"true"`
	Port     string `env:"PORT" env-required:"true"`
	UserName string `env:"USER" env-required:"true"`
	Password string `env:"PASSWORD" env-required:"true"`
	DbName   string `env:"DB" env-required:"true"`
	SslMode  string `env:"SSL_MODE" env-default:"disable"`
}