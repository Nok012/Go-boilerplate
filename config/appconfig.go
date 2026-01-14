package config

import (
	"context"

	"backend-service/internal/infrastructure/database"

	"github.com/sethvargo/go-envconfig"
)

var conf *AppConfig

type AppConfig struct {
	Client   *database.Config
	ApiKey   string `env:"API_KEY"`
	Port     string `env:"API_PORT"`
	Env      string `env:"APP_ENV"`
	Basepath string `env:"BASE_PATH"`
}

func GetAppconfig() *AppConfig {
	var config AppConfig
	if err := envconfig.Process(context.Background(), &config); err != nil {
		panic(err)
	}

	conf = &config

	return conf
}
