package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/writer"
)

var addProjectCmd = &cobra.Command{
	Use:   "add-project",
	Short: "Create a new project",
	RunE:  runAddProject,
}

var addProjectOpts struct {
	title     string
	notes     string
	when      string
	deadline  string
	tags      string
	area      string
	todos     string
	completed bool
	canceled  bool
}

func init() {
	addProjectCmd.Flags().StringVar(&addProjectOpts.title, "title", "", "project title (required)")
	addProjectCmd.Flags().StringVar(&addProjectOpts.notes, "notes", "", "project notes")
	addProjectCmd.Flags().StringVar(&addProjectOpts.when, "when", "", "when to start")
	addProjectCmd.Flags().StringVar(&addProjectOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	addProjectCmd.Flags().StringVar(&addProjectOpts.tags, "tags", "", "comma-separated tags")
	addProjectCmd.Flags().StringVar(&addProjectOpts.area, "area", "", "area name")
	addProjectCmd.Flags().StringVar(&addProjectOpts.todos, "todos", "", "comma-separated to-do titles")
	addProjectCmd.Flags().BoolVar(&addProjectOpts.completed, "completed", false, "mark as completed")
	addProjectCmd.Flags().BoolVar(&addProjectOpts.canceled, "canceled", false, "mark as canceled")
	addProjectCmd.MarkFlagRequired("title")
	rootCmd.AddCommand(addProjectCmd)
}

func runAddProject(cmd *cobra.Command, args []string) error {
	err := thingsWriter.AddProject(writer.AddProjectOpts{
		Title:     addProjectOpts.title,
		Notes:     addProjectOpts.notes,
		When:      addProjectOpts.when,
		Deadline:  addProjectOpts.deadline,
		Tags:      addProjectOpts.tags,
		Area:      addProjectOpts.area,
		Todos:     addProjectOpts.todos,
		Completed: addProjectOpts.completed,
		Canceled:  addProjectOpts.canceled,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
