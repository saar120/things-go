package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/writer"
)

var showOpts struct {
	query  string
	filter string
}

var showCmd = &cobra.Command{
	Use:   "show [id|list]",
	Short: "Open Things app to item or list",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 && showOpts.query == "" {
			return fmt.Errorf("either a positional id/list or --query is required")
		}
		opts := writer.ShowOpts{
			Query:  showOpts.query,
			Filter: showOpts.filter,
		}
		if len(args) == 1 {
			opts.ID = args[0]
		}
		if err := thingsWriter.ShowWithOpts(opts); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
		return nil
	},
}

func init() {
	showCmd.Flags().StringVar(&showOpts.query, "query", "", "show the first match for this name (equivalent to quick find)")
	showCmd.Flags().StringVar(&showOpts.filter, "filter", "", "comma-separated tag names to filter the view")
	rootCmd.AddCommand(showCmd)
}
