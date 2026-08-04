package eth

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/asaskevich/govalidator"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog/log"
)

const defaultRequestTTL = 5 * time.Second

type Config struct {
	URL        string        `mapstructure:"ETH_URL" valid:"url,required"`
	RequestTTL time.Duration `valid:"-"`
	FromBlock  *big.Int      `mapstructure:"ETH_FROM_BLOCK" valid:"-"`
}

type Client struct {
	conf      Config
	cl        *ethclient.Client
	chainID   *big.Int
	EIPSigner types.Signer
	errCh     chan error
	done      chan struct{}
}

func NewClient(conf Config) *Client {
	if conf.RequestTTL == 0 {
		conf.RequestTTL = defaultRequestTTL
	}
	return &Client{
		conf:  conf,
		errCh: make(chan error),
		done:  make(chan struct{}),
	}
}

func (c Config) Validate() error {
	_, err := govalidator.ValidateStruct(c)
	if err != nil {
		return fmt.Errorf("validate ethereum client config: %w", err)
	}

	return nil
}

func (c *Client) Dial() error {
	if err := c.conf.Validate(); err != nil {
		return fmt.Errorf("eth client: dial: %w", err)
	}

	cl, err := ethclient.Dial(c.conf.URL)
	if err != nil {
		return fmt.Errorf("eth client: dial: %w", err)
	}

	c.cl = cl

	ctx, cancel := context.WithTimeout(context.Background(), c.conf.RequestTTL)
	defer cancel()

	c.chainID, err = cl.NetworkID(ctx)
	if err != nil {
		return fmt.Errorf("eth client: dial: %w", err)
	}

	if c.conf.FromBlock == nil {
		headerNum, err := c.HeaderBlockNum()
		if err != nil {
			return fmt.Errorf("eth client: dial: get header: %w", err)
		}
		c.conf.FromBlock = headerNum
	}

	c.EIPSigner = types.LatestSignerForChainID(c.chainID)

	go c.drainErrors()

	return nil
}

func (c *Client) drainErrors() {
	logger := log.Logger.With().Str("pkg", "eth").Str("component", "errch").Logger()
	for {
		select {
		case err := <-c.errCh:
			logger.Error().Err(err).Msg("eth client error")
		case <-c.done:
			return
		}
	}
}

func (c *Client) Close() {
	close(c.done)
	if c.cl != nil {
		c.cl.Close()
	}
}

type Block struct {
	BlockNum int64
	Txs      []Tx
}

type Tx struct {
	BlockNum int64
	ID       string
	From     string
	To       string
	Value    *big.Int
}

func (b Block) TxList() []string {
	txList := make([]string, len(b.Txs))
	for i, v := range b.Txs {
		txList[i] = v.ID
	}
	return txList
}
