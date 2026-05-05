package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	App struct {
		Port    string `env:"APP_PORT"    env-default:"8080"`
		BaseURL string `env:"APP_BASE_URL" env-default:"http://localhost:8080"`
		GinMode string `env:"GIN_MODE"    env-default:"debug"`
	}

	DB struct {
		DSN string `env:"DATABASE_DSN" validate:"required"`
	}

	Redis struct {
		Address  string `env:"REDIS_ADDRESS"  env-default:"localhost:6379"`
		Password string `env:"REDIS_PASSWORD" env-default:""`
	}
}

func Load() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
