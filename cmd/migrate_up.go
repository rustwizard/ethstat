package cmd

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "apply migration to PG",
	Run: func(cmd *cobra.Command, args []string) {
		log := zerolog.New(os.Stdout).With().Caller().Logger().With().Str("command", "migrate up").Logger()

		m, err := newMigrator()
		if err != nil {
			log.Fatal().Err(err).Msg("create migrator")
		}

		if err := m.Migrate(cmd.Context()); err != nil {
			log.Fatal().Err(err).Msg("apply migrations")
		}

		log.Info().Msg("applied migrations")
	},
}

func init() {
	migrateCmd.AddCommand(migrateUpCmd)
}
