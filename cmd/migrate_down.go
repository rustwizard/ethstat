package cmd

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "delete migration from PG",
	Run: func(cmd *cobra.Command, args []string) {
		log := zerolog.New(os.Stdout).With().Caller().Logger().With().Str("command", "migrate down").Logger()

		m, err := newMigrator()
		if err != nil {
			log.Fatal().Err(err).Msg("create migrator")
		}

		if err := m.MigrateTo(cmd.Context(), 0); err != nil {
			log.Fatal().Err(err).Msg("rollback migrations")
		}

		log.Info().Msg("rolled back migrations")
	},
}

func init() {
	migrateCmd.AddCommand(migrateDownCmd)
}
