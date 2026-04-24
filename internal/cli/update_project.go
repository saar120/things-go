package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/config"
	"github.com/saaramrani/things-go/internal/writer"
)

var updateProjectCmd = &cobra.Command{
	Use:   "update-project [id]",
	Short: "Update an existing project",
	Args:  cobra.ExactArgs(1),
	RunE:  runUpdateProject,
}

var updateProjectOpts struct {
	title          string
	notes          string
	when           string
	deadline       string
	tags           string
	addTags        string
	area           string
	areaID         string
	appendNotes    string
	prependNotes   string
	completed      bool
	canceled       bool
	creationDate   string
	completionDate string
	reveal         bool
	xSuccess       string
	xError         string
	xSource        string
	clear          []string
}

func init() {
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.title, "title", "", "new title")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.notes, "notes", "", "replace notes")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.when, "when", "", "when to start")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.tags, "tags", "", "replace tags (comma-separated)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.addTags, "add-tags", "", "add tags (comma-separated)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.area, "area", "", "move to area (by name)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.areaID, "area-id", "", "move to area (by UUID)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.appendNotes, "append-notes", "", "append to notes")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.prependNotes, "prepend-notes", "", "prepend to notes")
	updateProjectCmd.Flags().BoolVar(&updateProjectOpts.completed, "completed", false, "mark as completed")
	updateProjectCmd.Flags().BoolVar(&updateProjectOpts.canceled, "canceled", false, "mark as canceled")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.creationDate, "creation-date", "", "ISO8601 creation date override")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.completionDate, "completion-date", "", "ISO8601 completion date override")
	updateProjectCmd.Flags().BoolVar(&updateProjectOpts.reveal, "reveal", false, "navigate to the updated project in Things")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.xSuccess, "x-success", "", "x-callback-url on success")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.xError, "x-error", "", "x-callback-url on error")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.xSource, "x-source", "", "x-callback-url source app name")
	updateProjectCmd.Flags().StringSliceVar(&updateProjectOpts.clear, "clear", nil, "clear a field: when|deadline|tags|notes|area (repeatable)")
	rootCmd.AddCommand(updateProjectCmd)
}

func runUpdateProject(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadFrom(configPath)
	if err != nil || cfg.AuthToken == "" {
		return ErrConfig("auth-token required. Run: things config set auth-token <token>")
	}

	err = thingsWriter.UpdateProject(writer.UpdateProjectOpts{
		ID:             args[0],
		AuthToken:      cfg.AuthToken,
		Title:          updateProjectOpts.title,
		Notes:          updateProjectOpts.notes,
		When:           updateProjectOpts.when,
		Deadline:       updateProjectOpts.deadline,
		Tags:           updateProjectOpts.tags,
		AddTags:        updateProjectOpts.addTags,
		Area:           updateProjectOpts.area,
		AreaID:         updateProjectOpts.areaID,
		AppendNotes:    updateProjectOpts.appendNotes,
		PrependNotes:   updateProjectOpts.prependNotes,
		Completed:      updateProjectOpts.completed,
		Canceled:       updateProjectOpts.canceled,
		CreationDate:   updateProjectOpts.creationDate,
		CompletionDate: updateProjectOpts.completionDate,
		Reveal:         updateProjectOpts.reveal,
		XSuccess:       updateProjectOpts.xSuccess,
		XError:         updateProjectOpts.xError,
		XSource:        updateProjectOpts.xSource,
		Clear:          updateProjectOpts.clear,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
