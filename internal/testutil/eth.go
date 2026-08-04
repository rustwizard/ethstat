package testutil

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/rustwizard/ethstat/internal/eth"
)

var (
	testKey, _  = crypto.HexToECDSA("b71c71a67e1177ad4e901695e1b4b9ee17ae16c6668d313eac2f96dbcda3f291")
	testAddr    = crypto.PubkeyToAddress(testKey.PublicKey)
	testKey2, _ = crypto.HexToECDSA("7ee346e3f7efc685250053bfbafbfc880d58dc6145247053d4fb3cb0f66dfcb2")
	testAddr2   = crypto.PubkeyToAddress(testKey2.PublicKey)

	ether = big.NewInt(1e18)
	gwei  = big.NewInt(1e9)
)

func SetupSimulatedBackend(t *testing.T, numBlocks int) *eth.Client {
	t.Helper()

	alloc := types.GenesisAlloc{
		testAddr:  {Balance: new(big.Int).Mul(big.NewInt(1000), ether)},
		testAddr2: {Balance: big.NewInt(0)},
	}

	backend := simulated.NewBackend(alloc)
	t.Cleanup(func() { _ = backend.Close() })

	simClient := backend.Client()

	chainID, err := simClient.ChainID(context.Background())
	if err != nil {
		t.Fatalf("get chain id: %v", err)
	}

	for i := 0; i < numBlocks; i++ {
		nonce, err := simClient.PendingNonceAt(context.Background(), testAddr)
		if err != nil {
			t.Fatalf("get nonce: %v", err)
		}

		tx := types.NewTx(&types.DynamicFeeTx{
			ChainID:   chainID,
			Nonce:     nonce,
			GasTipCap: new(big.Int).Set(gwei),
			GasFeeCap: new(big.Int).Mul(gwei, big.NewInt(50)),
			Gas:       21000,
			To:        &testAddr2,
			Value:     new(big.Int).Mul(big.NewInt(int64(i+1)), ether),
		})

		signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), testKey)
		if err != nil {
			t.Fatalf("sign tx: %v", err)
		}

		if err := simClient.SendTransaction(context.Background(), signedTx); err != nil {
			t.Fatalf("send tx: %v", err)
		}

		backend.Commit()
	}

	client := eth.NewClient(eth.Config{FromBlock: big.NewInt(0)})
	client.SetReader(simClient, func() { _ = backend.Close() })
	client.EIPSigner = types.LatestSignerForChainID(chainID)

	return client
}
