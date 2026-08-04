package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EthBlockItem struct {
	BlockNum int64    `db:"block_num"`
	Txs      []string `db:"txs"`
}

type TxItem struct {
	ID       string `db:"tx_id"`
	BlockNum int64  `db:"block_num"`
	From     string `db:"from_addr"`
	To       string `db:"to_addr"`
	Value    string `db:"value"`
}

type EthBlocks struct {
	db *pgxpool.Pool
}

func NewETHBlocks(db *pgxpool.Pool) EthBlocks {
	return EthBlocks{db: db}
}

func (r EthBlocks) Put(ctx context.Context, item EthBlockItem) error {
	_, err := r.db.Exec(ctx, `INSERT INTO eth_blocks(block_num, txs) VALUES($1, $2) ON CONFLICT DO NOTHING`,
		item.BlockNum, item.Txs)
	if err != nil {
		return fmt.Errorf("repository: eth blocks: put item: %w", err)
	}
	return nil
}

func (r EthBlocks) PutTxs(ctx context.Context, txs []TxItem) error {
	batch := &pgx.Batch{}
	for _, tx := range txs {
		batch.Queue(
			`INSERT INTO eth_txs(block_num, tx_id, from_addr, to_addr, value) VALUES($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			tx.BlockNum, tx.ID, tx.From, tx.To, tx.Value,
		)
	}

	br := r.db.SendBatch(ctx, batch)
	defer func() { _ = br.Close() }()
	if _, err := br.Exec(); err != nil {
		return fmt.Errorf("repository: eth blocks: put txs: %w", err)
	}

	return nil
}
