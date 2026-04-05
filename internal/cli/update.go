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
	heading          string
	appendNotes      string
	prependNotes     string
	completed        bool
	canceled         bool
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
	updateCmd.Flags().StringVar(&updateOpts.list, "list", "", "move to project/area")
	updateCmd.Flags().StringVar(&updateOpts.heading, "heading", "", "move to heading")
	updateCmd.Flags().StringVar(&updateOpts.appendNotes, "append-notes", "", "append to notes")
	updateCmd.Flags().StringVar(&updateOpts.prependNotes, "prepend-notes", "", "prepend to notes")
	updateCmd.Flags().BoolVar(&updateOpts.completed, "completed", false, "mark as completed")
	updateCmd.Flags().BoolVar(&updateOpts.canceled, "canceled", false, "mark as canceled")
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
		Heading:          updateOpts.heading,
		AppendNotes:      updateOpts.appendNotes,
		PrependNotes:     updateOpts.prependNotes,
		Completed:        updateOpts.completed,
		Canceled:         updateOpts.canceled,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
