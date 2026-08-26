package config

type Logger struct {
	Development       bool   `env:"DEVELOPMENT" env-default:"false"`
	DisableCaller     bool   `env:"DISABLE_CALLER" env-default:"false"`
	DisableStacktrace bool   `env:"DISABLE_STACKTRACE" env-default:"false"`
	Encoding          string `env:"ENCODING" env-default:"console"`
	Level             string `env:"LEVEL" env-default:"info"`
}
