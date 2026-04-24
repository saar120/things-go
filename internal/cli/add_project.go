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
	title          string
	notes          string
	when           string
	deadline       string
	tags           string
	area           string
	areaID         string
	todos          string
	completed      bool
	canceled       bool
	creationDate   string
	completionDate string
	reveal         bool
	xSuccess       string
	xError         string
	xSource        string
}

func init() {
	addProjectCmd.Flags().StringVar(&addProjectOpts.title, "title", "", "project title (required)")
	addProjectCmd.Flags().StringVar(&addProjectOpts.notes, "notes", "", "project notes")
	addProjectCmd.Flags().StringVar(&addProjectOpts.when, "when", "", "when to start")
	addProjectCmd.Flags().StringVar(&addProjectOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	addProjectCmd.Flags().StringVar(&addProjectOpts.tags, "tags", "", "comma-separated tags")
	addProjectCmd.Flags().StringVar(&addProjectOpts.area, "area", "", "area name")
	addProjectCmd.Flags().StringVar(&addProjectOpts.areaID, "area-id", "", "area UUID (takes precedence over --area)")
	addProjectCmd.Flags().StringVar(&addProjectOpts.todos, "todos", "", "comma-separated to-do titles")
	addProjectCmd.Flags().BoolVar(&addProjectOpts.completed, "completed", false, "mark as completed")
	addProjectCmd.Flags().BoolVar(&addProjectOpts.canceled, "canceled", false, "mark as canceled")
	addProjectCmd.Flags().StringVar(&addProjectOpts.creationDate, "creation-date", "", "ISO8601 creation date override")
	addProjectCmd.Flags().StringVar(&addProjectOpts.completionDate, "completion-date", "", "ISO8601 completion date override")
	addProjectCmd.Flags().BoolVar(&addProjectOpts.reveal, "reveal", false, "navigate to the new project in Things")
	addProjectCmd.Flags().StringVar(&addProjectOpts.xSuccess, "x-success", "", "x-callback-url on success")
	addProjectCmd.Flags().StringVar(&addProjectOpts.xError, "x-error", "", "x-callback-url on error")
	addProjectCmd.Flags().StringVar(&addProjectOpts.xSource, "x-source", "", "x-callback-url source app name")
	addProjectCmd.MarkFlagRequired("title")
	rootCmd.AddCommand(addProjectCmd)
}

func runAddProject(cmd *cobra.Command, args []string) error {
	err := thingsWriter.AddProject(writer.AddProjectOpts{
		Title:          addProjectOpts.title,
		Notes:          addProjectOpts.notes,
		When:           addProjectOpts.when,
		Deadline:       addProjectOpts.deadline,
		Tags:           addProjectOpts.tags,
		Area:           addProjectOpts.area,
		AreaID:         addProjectOpts.areaID,
		Todos:          addProjectOpts.todos,
		Completed:      addProjectOpts.completed,
		Canceled:       addProjectOpts.canceled,
		CreationDate:   addProjectOpts.creationDate,
		CompletionDate: addProjectOpts.completionDate,
		Reveal:         addProjectOpts.reveal,
		XSuccess:       addProjectOpts.xSuccess,
		XError:         addProjectOpts.xError,
		XSource:        addProjectOpts.xSource,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
