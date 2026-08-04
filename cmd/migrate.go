package cmd

import (
	"context"
	"fmt"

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
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		Conf.PG.User, Conf.PG.Password, Conf.PG.Host, Conf.PG.Port, Conf.PG.Name, Conf.PG.SSL,
	)

	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	m, err := migrate.NewMigrator(context.Background(), conn, "schema_version")
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}

	if err := m.LoadMigrations(scripts.Migrations); err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}

	return m, nil
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
