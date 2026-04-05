package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show [id|list]",
	Short: "Open Things app to item or list",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := thingsWriter.Show(args[0]); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
