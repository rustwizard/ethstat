package pg

import (
	"context"
	"fmt"
	"net/url"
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

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Path:   cfg.Name,
		RawQuery: url.Values{
			"sslmode":        []string{cfg.SSL},
			"pool_max_conns": []string{fmt.Sprintf("%d", cfg.PoolSize)},
		}.Encode(),
	}

	poolConfig, err := pgxpool.ParseConfig(u.String())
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
