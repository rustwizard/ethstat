package cmd

import (
	"fmt"
	"os"

	"github.com/rustwizard/ethstat/internal/config"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	Conf    *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "ethstat",
	Short: "service for parsing ethereum blocks",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		conf, err := config.Load(cfgFile)
		if err != nil {
			return err
		}
		Conf = conf
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ethstat.yaml)")
}
