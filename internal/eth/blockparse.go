package eth

import (
	"github.com/ethereum/go-ethereum/core/types"
)

func (c *Client) ParseBlocks(in <-chan *types.Block) <-chan Block {
	out := make(chan Block)
	go func() {
		defer close(out)
		for block := range in {
			ethBlock := Block{BlockNum: block.Number().Int64()}
			ethBlock.Txs = c.extractTxs(ethBlock.BlockNum, block.Transactions())
			if len(ethBlock.Txs) > 0 {
				out <- ethBlock
			}
		}
	}()
	return out
}

func (c *Client) extractTxs(blockNum int64, txs types.Transactions) []Tx {
	var result []Tx
	for _, tx := range txs {
		if tx.Value().Sign() <= 0 {
			continue
		}
		from, err := types.Sender(c.EIPSigner, tx)
		if err != nil {
			select {
			case c.errCh <- err:
			default:
			}
			continue
		}
		to := tx.To()
		if to == nil {
			continue
		}
		result = append(result, Tx{
			BlockNum: blockNum,
			ID:       tx.Hash().String(),
			From:     from.String(),
			To:       to.String(),
			Value:    tx.Value(),
		})
	}
	return result
}
