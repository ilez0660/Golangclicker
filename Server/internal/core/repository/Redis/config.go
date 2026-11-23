package core_redis_repository

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host string `envconfig:"HOST" requiresd:"true"`
	Port string `envconfig:"PORT" default:"6379"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("REDIS", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	return config, nil
}

func NewCofigMust() string {
	config, err := NewConfig()
	conf := fmt.Sprintf(
		"%s:%s",
		config.Host,
		config.Port,
	)
	if err != nil {
		err = fmt.Errorf("redis connection config: %w", err)
		panic(err)
	}
	return conf
}
