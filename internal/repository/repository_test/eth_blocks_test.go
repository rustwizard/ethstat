package repository_test

import (
	"context"
	"testing"

	"github.com/rustwizard/ethstat/internal/repository"
	"github.com/rustwizard/ethstat/internal/testutil"
	"github.com/stretchr/testify/require"
)

func Test_EthBlocks_Put(t *testing.T) {
	db := testutil.SetupPostgres(t)

	r := repository.NewETHBlocks(db)
	err := r.Put(context.Background(), repository.EthBlockItem{
		BlockNum: 1,
		Txs:      []string{"tx1", "tx2", "tx3"},
	})
	require.NoError(t, err)
}

func Test_EthBlocks_PutTxs(t *testing.T) {
	db := testutil.SetupPostgres(t)

	r := repository.NewETHBlocks(db)
	err := r.Put(context.Background(), repository.EthBlockItem{
		BlockNum: 1,
		Txs:      []string{"tx1"},
	})
	require.NoError(t, err)

	err = r.PutTxs(context.Background(), []repository.TxItem{
		{ID: "tx1", BlockNum: 1, From: "0xaaa", To: "0xbbb", Value: "1000000"},
	})
	require.NoError(t, err)
}

func Test_EthBlocks_DuplicateBlockNum(t *testing.T) {
	db := testutil.SetupPostgres(t)

	r := repository.NewETHBlocks(db)
	err := r.Put(context.Background(), repository.EthBlockItem{
		BlockNum: 2,
		Txs:      []string{"dup1"},
	})
	require.NoError(t, err)

	err = r.Put(context.Background(), repository.EthBlockItem{
		BlockNum: 2,
		Txs:      []string{"dup2"},
	})
	require.NoError(t, err)
}
