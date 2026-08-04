package eth

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/rs/zerolog/log"
)

var l = log.Logger.With().Str("pkg", "eth").Logger()

func (c *Client) FetchBlocks() <-chan *types.Block {
	out := make(chan *types.Block)

	blockNum := c.conf.FromBlock
	go func() {
		defer close(out)
		for {
			headerNum, err := c.HeaderBlockNum()
			if err != nil {
				c.errCh <- err
				time.Sleep(5 * time.Second)
				continue
			}
			l.Info().Int64("header_block_num", headerNum.Int64()).Msg("fetch block")

			if blockNum.Int64() >= headerNum.Int64() {
				time.Sleep(5 * time.Second)
				continue
			}
			l.Info().Int64("block_num", blockNum.Int64()).Msg("fetch block")
			block, err := c.BlockByNumber(blockNum)
			if err != nil {
				c.errCh <- err
				continue
			}
			out <- block
			blockNum.Add(blockNum, big.NewInt(1))
		}
	}()
	return out
}

func (c *Client) BlockByNumber(blockNum *big.Int) (*types.Block, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.conf.RequestTTL)
	defer cancel()

	block, err := c.cl.BlockByNumber(ctx, blockNum)
	if err != nil {
		return block, fmt.Errorf("fetch block: get block by number: %w", err)
	}

	return block, nil
}

func (c *Client) HeaderBlockNum() (*big.Int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.conf.RequestTTL)
	defer cancel()
	header, err := c.cl.HeaderByNumber(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("get header block: %w", err)
	}

	return header.Number, nil
}
