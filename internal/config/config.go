package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	DSN      string `yaml:"dsn"`
	Loglevel string `yaml:"loglevel"`
}

func New() (*Config, error) {
	var cfg Config

	err := cleanenv.ReadConfig("config.yml", &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
