package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/config"
	"github.com/saaramrani/things-go/internal/writer"
)

var updateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update an existing to-do",
	Args:  cobra.ExactArgs(1),
	RunE:  runUpdate,
}

var updateOpts struct {
	title            string
	notes            string
	when             string
	deadline         string
	tags             string
	addTags          string
	checklist        string
	appendChecklist  string
	prependChecklist string
	list             string
	listID           string
	heading          string
	headingID        string
	appendNotes      string
	prependNotes     string
	completed        bool
	canceled         bool
	creationDate     string
	completionDate   string
	reveal           bool
	xSuccess         string
	xError           string
	xSource          string
	clear            []string
}

func init() {
	updateCmd.Flags().StringVar(&updateOpts.title, "title", "", "new title")
	updateCmd.Flags().StringVar(&updateOpts.notes, "notes", "", "replace notes")
	updateCmd.Flags().StringVar(&updateOpts.when, "when", "", "when to start")
	updateCmd.Flags().StringVar(&updateOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	updateCmd.Flags().StringVar(&updateOpts.tags, "tags", "", "replace tags (comma-separated)")
	updateCmd.Flags().StringVar(&updateOpts.addTags, "add-tags", "", "add tags (comma-separated)")
	updateCmd.Flags().StringVar(&updateOpts.checklist, "checklist", "", "replace checklist (comma-separated)")
	updateCmd.Flags().StringVar(&updateOpts.appendChecklist, "append-checklist", "", "append checklist items")
	updateCmd.Flags().StringVar(&updateOpts.prependChecklist, "prepend-checklist", "", "prepend checklist items")
	updateCmd.Flags().StringVar(&updateOpts.list, "list", "", "move to project/area (by name)")
	updateCmd.Flags().StringVar(&updateOpts.listID, "list-id", "", "move to project/area (by UUID)")
	updateCmd.Flags().StringVar(&updateOpts.heading, "heading", "", "move to heading (by name)")
	updateCmd.Flags().StringVar(&updateOpts.headingID, "heading-id", "", "move to heading (by UUID)")
	updateCmd.Flags().StringVar(&updateOpts.appendNotes, "append-notes", "", "append to notes")
	updateCmd.Flags().StringVar(&updateOpts.prependNotes, "prepend-notes", "", "prepend to notes")
	updateCmd.Flags().BoolVar(&updateOpts.completed, "completed", false, "mark as completed")
	updateCmd.Flags().BoolVar(&updateOpts.canceled, "canceled", false, "mark as canceled")
	updateCmd.Flags().StringVar(&updateOpts.creationDate, "creation-date", "", "ISO8601 creation date override")
	updateCmd.Flags().StringVar(&updateOpts.completionDate, "completion-date", "", "ISO8601 completion date override")
	updateCmd.Flags().BoolVar(&updateOpts.reveal, "reveal", false, "navigate to the updated item in Things")
	updateCmd.Flags().StringVar(&updateOpts.xSuccess, "x-success", "", "x-callback-url on success")
	updateCmd.Flags().StringVar(&updateOpts.xError, "x-error", "", "x-callback-url on error")
	updateCmd.Flags().StringVar(&updateOpts.xSource, "x-source", "", "x-callback-url source app name")
	updateCmd.Flags().StringSliceVar(&updateOpts.clear, "clear", nil, "clear a field: when|deadline|tags|notes|list|heading|checklist (repeatable)")
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadFrom(configPath)
	if err != nil || cfg.AuthToken == "" {
		return ErrConfig("auth-token required. Run: things config set auth-token <token>")
	}

	err = thingsWriter.Update(writer.UpdateOpts{
		ID:               args[0],
		AuthToken:        cfg.AuthToken,
		Title:            updateOpts.title,
		Notes:            updateOpts.notes,
		When:             updateOpts.when,
		Deadline:         updateOpts.deadline,
		Tags:             updateOpts.tags,
		AddTags:          updateOpts.addTags,
		Checklist:        updateOpts.checklist,
		AppendChecklist:  updateOpts.appendChecklist,
		PrependChecklist: updateOpts.prependChecklist,
		List:             updateOpts.list,
		ListID:           updateOpts.listID,
		Heading:          updateOpts.heading,
		HeadingID:        updateOpts.headingID,
		AppendNotes:      updateOpts.appendNotes,
		PrependNotes:     updateOpts.prependNotes,
		Completed:        updateOpts.completed,
		Canceled:         updateOpts.canceled,
		CreationDate:     updateOpts.creationDate,
		CompletionDate:   updateOpts.completionDate,
		Reveal:           updateOpts.reveal,
		XSuccess:         updateOpts.xSuccess,
		XError:           updateOpts.xError,
		XSource:          updateOpts.xSource,
		Clear:            updateOpts.clear,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
