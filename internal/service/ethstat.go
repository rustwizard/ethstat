package service

import (
	"context"
	"sync"

	"github.com/rs/zerolog/log"
	"github.com/rustwizard/ethstat/internal/eth"
	"github.com/rustwizard/ethstat/internal/repository"
)

type ETHStat struct {
	ethCl        *eth.Client
	ethBlockRepo repository.EthBlocks
}

type Option func(*ETHStat)

func NewETHStat(opts ...Option) *ETHStat {
	svc := &ETHStat{}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

func WithETHClient(ethCl *eth.Client) Option {
	return func(e *ETHStat) {
		e.ethCl = ethCl
	}
}

func WithETHBlockRepository(ethBlockRepo repository.EthBlocks) Option {
	return func(e *ETHStat) {
		e.ethBlockRepo = ethBlockRepo
	}
}

func (e *ETHStat) Run(ctx context.Context) <-chan error {
	return e.saveToDB(ctx, e.ethCl.ParseBlocks(e.ethCl.FetchBlocks(ctx)))
}

func (e *ETHStat) saveToDB(ctx context.Context, in <-chan eth.Block) <-chan error {
	const bufSize = 64
	errCh := make(chan error, bufSize)
	txCh := make(chan []eth.Tx, bufSize)
	var wg sync.WaitGroup

	wg.Add(2)
	go e.saveBlocks(ctx, errCh, txCh, in, &wg)
	go e.saveTxs(ctx, errCh, txCh, &wg)

	go func() {
		wg.Wait()
		close(errCh)
	}()

	return errCh
}

func (e *ETHStat) saveBlocks(
	ctx context.Context,
	errCh chan<- error,
	txCh chan<- []eth.Tx,
	in <-chan eth.Block,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	defer close(txCh)

	for {
		select {
		case <-ctx.Done():
			return
		case block, ok := <-in:
			if !ok {
				return
			}
			log.Info().Str("pkg", "ethstat").Interface("block", block).Msg("save block")
			if err := e.ethBlockRepo.Put(ctx, repository.EthBlockItem{
				BlockNum: block.BlockNum,
				Txs:      block.TxList(),
			}); err != nil {
				errCh <- err
				continue
			}
			txCh <- block.Txs
		}
	}
}

func (e *ETHStat) saveTxs(
	ctx context.Context,
	errCh chan<- error,
	txCh <-chan []eth.Tx,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case txs, ok := <-txCh:
			if !ok {
				return
			}
			log.Info().Str("pkg", "ethstat").Interface("txs", txs).Msg("save txns")
			if err := e.ethBlockRepo.PutTxs(ctx, e.marshalTxs(txs)); err != nil {
				errCh <- err
			}
		}
	}
}

func (e *ETHStat) marshalTxs(txs []eth.Tx) []repository.TxItem {
	txItems := make([]repository.TxItem, len(txs))
	for i, tx := range txs {
		txItems[i] = repository.TxItem{
			ID:       tx.ID,
			BlockNum: tx.BlockNum,
			From:     tx.From,
			To:       tx.To,
			Value:    tx.Value.String(),
		}
	}
	return txItems
}
