package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/rustwizard/ethstat/internal/eth"
	"github.com/rustwizard/ethstat/internal/pg"
	"github.com/spf13/viper"
)

type Config struct {
	PG  pg.Config  `mapstructure:"PG"`
	ETH eth.Config `mapstructure:"ETH"`
}

// envKeys lists all config keys explicitly bound to environment variables,
// so that env-only configuration works with Unmarshal.
var envKeys = []string{
	"PG.HOST", "PG.PORT", "PG.USER", "PG.PASSWORD", "PG.NAME", "PG.SSL", "PG.POOL_SIZE",
	"ETH.URL", "ETH.FROM_BLOCK",
}

// Load reads the config from the given file path (or $HOME/.ethstat.yaml
// when path is empty) and from environment variables.
func Load(path string) (*Config, error) {
	v := viper.New()

	if path != "" {
		v.SetConfigFile(path)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get user home dir: %w", err)
		}
		v.AddConfigPath(home)
		v.SetConfigName(".ethstat")
	}

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	for _, key := range envKeys {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("bind env %s: %w", key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	} else {
		log.Info().Str("file", v.ConfigFileUsed()).Msg("using config file")
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	log.Info().Interface("config", conf).Msg("config loaded")
	return &conf, nil
}
