package repository_test

import (
	"context"
	"testing"

	"github.com/rustwizard/ethstat/internal/pg"
	"github.com/rustwizard/ethstat/internal/repository"
	"github.com/stretchr/testify/require"
)

func Test_EthBlocks_Put(t *testing.T) {
	db, err := pg.Connect(&pg.Config{
		Host:     "127.0.0.1",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		Name:     "ethstat",
		SSL:      "disable",
		PoolSize: 1000,
	})
	require.NoError(t, err)

	r := repository.NewETHBlocks(db)
	err = r.Put(context.Background(), repository.EthBlockItem{
		BlockNum: 1003,
		Txs:      []string{"test100", "test200", "test300"},
	})
	require.NoError(t, err)
}
