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

	blockNum := new(big.Int).Set(c.conf.FromBlock)
	go func() {
		defer close(out)
		for {
			headerNum, err := c.HeaderBlockNum()
			if err != nil {
				select {
				case c.errCh <- err:
				default:
				}
				time.Sleep(5 * time.Second)
				continue
			}
			if headerNum == nil {
				time.Sleep(5 * time.Second)
				continue
			}
			l.Info().Int64("header_block_num", headerNum.Int64()).Msg("fetch block")

			if blockNum.Cmp(headerNum) >= 0 {
				time.Sleep(5 * time.Second)
				continue
			}
			l.Info().Int64("block_num", blockNum.Int64()).Msg("fetch block")
			block, err := c.BlockByNumber(blockNum)
			if err != nil {
				select {
				case c.errCh <- err:
				default:
				}
				continue
			}
			out <- block
			blockNum = new(big.Int).Add(blockNum, big.NewInt(1))
		}
	}()
	return out
}

func (c *Client) BlockByNumber(blockNum *big.Int) (*types.Block, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.conf.RequestTTL)
	defer cancel()

	block, err := c.reader.BlockByNumber(ctx, blockNum)
	if err != nil {
		return nil, fmt.Errorf("fetch block: get block by number: %w", err)
	}

	return block, nil
}

func (c *Client) HeaderBlockNum() (*big.Int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.conf.RequestTTL)
	defer cancel()
	header, err := c.reader.HeaderByNumber(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("get header block: %w", err)
	}

	return header.Number, nil
}
