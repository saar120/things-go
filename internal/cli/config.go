package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadFrom(configPath)
		if err != nil {
			return err
		}
		return printJSON(cmd, cfg)
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a configuration value",
}

var configSetAuthTokenCmd = &cobra.Command{
	Use:   "auth-token [token]",
	Short: "Set the auth token for update operations",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadFrom(configPath)
		if err != nil {
			cfg = &config.Config{}
		}
		cfg.AuthToken = args[0]
		if err := cfg.SaveTo(configPath); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
		return nil
	},
}

func init() {
	configSetCmd.AddCommand(configSetAuthTokenCmd)
	configCmd.AddCommand(configShowCmd, configSetCmd)
	rootCmd.AddCommand(configCmd)
}
