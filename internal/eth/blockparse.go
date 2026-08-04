package eth

import (
	"github.com/ethereum/go-ethereum/core/types"
)

func (c *Client) ParseBlocks(in <-chan *types.Block) <-chan Block {
	out := make(chan Block)
	go func() {
		defer close(out)
		for block := range in {
			ethBlock := Block{
				BlockNum: block.Number().Int64(),
			}

			for _, tx := range block.Transactions() {
				if tx.Value().Int64() > 0 {
					from, err := types.Sender(c.EIPSigner, tx)
					if err != nil {
						c.errCh <- err
						continue
					}

					ethBlock.Txs = append(ethBlock.Txs, Tx{
						BlockNum: block.Number().Int64(),
						ID:       tx.Hash().String(),
						From:     from.String(),
						To:       tx.To().String(),
						Value:    tx.Value(),
					})
				}
			}

			if len(ethBlock.Txs) > 0 {
				out <- ethBlock
			}
		}
	}()

	return out
}
