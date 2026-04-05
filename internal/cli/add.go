package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/writer"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Create a new to-do",
	RunE:  runAdd,
}

var addOpts struct {
	title     string
	notes     string
	when      string
	deadline  string
	tags      string
	checklist string
	list      string
	heading   string
	completed bool
	canceled  bool
}

func init() {
	addCmd.Flags().StringVar(&addOpts.title, "title", "", "to-do title (required)")
	addCmd.Flags().StringVar(&addOpts.notes, "notes", "", "to-do notes")
	addCmd.Flags().StringVar(&addOpts.when, "when", "", "when to start (today, tomorrow, evening, anytime, someday, or date)")
	addCmd.Flags().StringVar(&addOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	addCmd.Flags().StringVar(&addOpts.tags, "tags", "", "comma-separated tags")
	addCmd.Flags().StringVar(&addOpts.checklist, "checklist", "", "comma-separated checklist items")
	addCmd.Flags().StringVar(&addOpts.list, "list", "", "project or area name")
	addCmd.Flags().StringVar(&addOpts.heading, "heading", "", "heading within project")
	addCmd.Flags().BoolVar(&addOpts.completed, "completed", false, "mark as completed")
	addCmd.Flags().BoolVar(&addOpts.canceled, "canceled", false, "mark as canceled")
	addCmd.MarkFlagRequired("title")
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	err := thingsWriter.Add(writer.AddOpts{
		Title:     addOpts.title,
		Notes:     addOpts.notes,
		When:      addOpts.when,
		Deadline:  addOpts.deadline,
		Tags:      addOpts.tags,
		Checklist: addOpts.checklist,
		List:      addOpts.list,
		Heading:   addOpts.heading,
		Completed: addOpts.completed,
		Canceled:  addOpts.canceled,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
