package cli

import "github.com/spf13/cobra"

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search tasks by name",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		todos, err := thingsReader.SearchTodos(args[0])
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, todos)
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
