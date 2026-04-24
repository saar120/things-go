package cli

import "github.com/spf13/cobra"

var getCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get a single item (to-do, project, or heading) by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		item, err := thingsReader.Get(args[0])
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, item)
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
