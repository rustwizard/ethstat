package pg

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type Config struct {
	Host     string `mapstructure:"HOST"`
	Port     int    `mapstructure:"PORT"`
	User     string `mapstructure:"USER"`
	Password string `mapstructure:"PASSWORD"`
	Name     string `mapstructure:"NAME"`
	SSL      string `mapstructure:"SSL"`
	PoolSize int    `mapstructure:"POOL_SIZE"`
}

func Connect(cfg *Config) (*pgxpool.Pool, error) {
	logger := zerolog.New(os.Stdout).With().Str("pkg", "pg").Logger()

	args := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s&pool_max_conns=%d",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.SSL, cfg.PoolSize,
	)

	poolConfig, err := pgxpool.ParseConfig(args)
	if err != nil {
		logger.Error().Err(err).Msg("parse config")
		return nil, err
	}

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return conn.Ping(ctx)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		logger.Error().Err(err).Msg("connect")
		return nil, err
	}

	return pool, nil
}
