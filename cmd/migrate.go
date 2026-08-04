package cmd

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/tern/v2/migrate"
	"github.com/rustwizard/ethstat/scripts"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "A root command to execute SQL migrate scripts",
}

func newMigrator() (*migrate.Migrator, error) {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(Conf.PG.User, Conf.PG.Password),
		Host:   fmt.Sprintf("%s:%d", Conf.PG.Host, Conf.PG.Port),
		Path:   Conf.PG.Name,
		RawQuery: url.Values{
			"sslmode": []string{Conf.PG.SSL},
		}.Encode(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, u.String())
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	m, err := migrate.NewMigrator(ctx, conn, "schema_version")
	if err != nil {
		_ = conn.Close(ctx)
		return nil, fmt.Errorf("create migrator: %w", err)
	}

	if err := m.LoadMigrations(scripts.Migrations); err != nil {
		_ = conn.Close(ctx)
		return nil, fmt.Errorf("load migrations: %w", err)
	}

	return m, nil
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
