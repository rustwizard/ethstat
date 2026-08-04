package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/rustwizard/ethstat/internal/repository"
	"github.com/rustwizard/ethstat/internal/service"
	"github.com/rustwizard/ethstat/internal/testutil"
)

func TestRun(t *testing.T) {
	client := testutil.SetupSimulatedBackend(t, 5)
	t.Cleanup(client.Close)

	db := testutil.SetupPostgres(t)
	repo := repository.NewETHBlocks(db)

	svc := service.NewETHStat(
		service.WithETHClient(client),
		service.WithETHBlockRepository(repo),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errCh := svc.Run(ctx)

	var blockCount int
	for err := range errCh {
		if err != nil {
			t.Logf("pipeline error: %v", err)
		}
		blockCount++
		if blockCount >= 3 {
			cancel()
		}
	}
}
