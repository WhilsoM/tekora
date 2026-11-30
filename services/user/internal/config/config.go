package config

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	GrpcAddr string `env:"GRPC_ADDR" envDefault:":50051"`

	Postgres PostgresConfig
}

type PostgresConfig struct {
	URL string `env:"DATABASE_URL,required,notEmpty"`

	DBSchema          string        `env:"DB_SCHEMA,required"`
	MaxConns          int32         `env:"DB_MAX_CONNS" envDefault:"10"`
	MinIdleConns      int32         `env:"DB_MIN_IDLE_CONNS" envDefault:"0"`
	MaxConnLifetime   time.Duration `env:"DB_CONN_MAX_LIFETIME" envDefault:"1h"`
	MaxConnIdleTime   time.Duration `env:"DB_CONN_MAX_IDLE_TIME" envDefault:"10m"`
	HealthCheckPeriod time.Duration `env:"DB_HEALTH_CHECK_PERIOD" envDefault:"1m"`
}

func MustConfig(envPath string) *Config {
	err := godotenv.Load(envPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("parse config: %v", err)
	}

	return &cfg
}
