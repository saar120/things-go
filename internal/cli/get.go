package cli

import "github.com/spf13/cobra"

var getCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get a single item by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		todo, err := thingsReader.GetTodo(args[0])
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, todo)
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
