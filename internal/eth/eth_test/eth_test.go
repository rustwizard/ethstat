package eth_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/rustwizard/ethstat/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestBlockByNumber(t *testing.T) {
	client := testutil.SetupSimulatedBackend(t, 5)

	block, err := client.BlockByNumber(big.NewInt(3))
	require.NoError(t, err)
	require.NotNil(t, block)
	require.NotEmpty(t, block.Transactions())
}

func TestHeaderBlockNum(t *testing.T) {
	client := testutil.SetupSimulatedBackend(t, 3)

	num, err := client.HeaderBlockNum()
	require.NoError(t, err)
	require.NotNil(t, num)
	require.True(t, num.Int64() >= 3)
}

func TestFetchBlocks(t *testing.T) {
	client := testutil.SetupSimulatedBackend(t, 5)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := client.FetchBlocks(ctx)

	var blocks []int64
	for block := range ch {
		blocks = append(blocks, block.Number().Int64())
		if len(blocks) >= 3 {
			break
		}
	}

	require.Len(t, blocks, 3)
	for i := 1; i < len(blocks); i++ {
		require.Equal(t, blocks[i-1]+1, blocks[i])
	}
}

func TestParseBlocks(t *testing.T) {
	client := testutil.SetupSimulatedBackend(t, 3)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rawBlocks := client.FetchBlocks(ctx)
	parsed := client.ParseBlocks(rawBlocks)

	var results int
	for block := range parsed {
		require.NotNil(t, block)
		require.NotEmpty(t, block.Txs)
		require.NotNil(t, block.TxList())
		for _, tx := range block.Txs {
			require.NotEmpty(t, tx.ID)
			require.NotEmpty(t, tx.From)
			require.NotEmpty(t, tx.To)
			require.True(t, tx.Value.Sign() > 0)
		}
		results++
		if results >= 2 {
			break
		}
	}
	require.GreaterOrEqual(t, results, 1)
}
