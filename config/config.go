package config

import (
	"errors"
	"os"
)

type Config struct {
	AuthToken string
}

func NewConfigFromEnv() (Config, error) {
	cfg := Config{
		AuthToken: os.Getenv("ARTIFACTS_TOKEN"),
	}

	if cfg.AuthToken == "" {
		return Config{}, errors.New("переменная ARTIFACTS_TOKEN не найдена")
	}

	return cfg, nil
}
