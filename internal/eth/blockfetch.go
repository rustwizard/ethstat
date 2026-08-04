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

func (c *Client) FetchBlocks(ctx context.Context) <-chan *types.Block {
	out := make(chan *types.Block)

	blockNum := new(big.Int).Set(c.conf.FromBlock)
	go func() {
		defer close(out)
		for {
			if ctx.Err() != nil {
				return
			}

			headerNum, err := c.HeaderBlockNum()
			if err != nil {
				c.sendErr(err)
				sleep(ctx, 5*time.Second)
				continue
			}
			if headerNum == nil {
				sleep(ctx, 5*time.Second)
				continue
			}
			l.Info().Int64("header_block_num", headerNum.Int64()).Msg("fetch block")

			if blockNum.Cmp(headerNum) >= 0 {
				sleep(ctx, 5*time.Second)
				continue
			}
			l.Info().Int64("block_num", blockNum.Int64()).Msg("fetch block")
			block, err := c.BlockByNumber(blockNum)
			if err != nil {
				c.sendErr(err)
				continue
			}
			if !sendOrDone(ctx, out, block) {
				return
			}
			blockNum = new(big.Int).Add(blockNum, big.NewInt(1))
		}
	}()
	return out
}

func (c *Client) sendErr(err error) {
	select {
	case c.errCh <- err:
	default:
	}
}

func sendOrDone[T any](ctx context.Context, ch chan<- T, v T) bool {
	select {
	case ch <- v:
		return true
	case <-ctx.Done():
		return false
	}
}

func sleep(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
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
