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
	title        string
	notes        string
	when         string
	deadline     string
	tags         string
	addTags      string
	area         string
	appendNotes  string
	prependNotes string
	completed    bool
	canceled     bool
}

func init() {
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.title, "title", "", "new title")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.notes, "notes", "", "replace notes")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.when, "when", "", "when to start")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.tags, "tags", "", "replace tags (comma-separated)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.addTags, "add-tags", "", "add tags (comma-separated)")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.area, "area", "", "move to area")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.appendNotes, "append-notes", "", "append to notes")
	updateProjectCmd.Flags().StringVar(&updateProjectOpts.prependNotes, "prepend-notes", "", "prepend to notes")
	updateProjectCmd.Flags().BoolVar(&updateProjectOpts.completed, "completed", false, "mark as completed")
	updateProjectCmd.Flags().BoolVar(&updateProjectOpts.canceled, "canceled", false, "mark as canceled")
	rootCmd.AddCommand(updateProjectCmd)
}

func runUpdateProject(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadFrom(configPath)
	if err != nil || cfg.AuthToken == "" {
		return ErrConfig("auth-token required. Run: things config set auth-token <token>")
	}

	err = thingsWriter.UpdateProject(writer.UpdateProjectOpts{
		ID:           args[0],
		AuthToken:    cfg.AuthToken,
		Title:        updateProjectOpts.title,
		Notes:        updateProjectOpts.notes,
		When:         updateProjectOpts.when,
		Deadline:     updateProjectOpts.deadline,
		Tags:         updateProjectOpts.tags,
		AddTags:      updateProjectOpts.addTags,
		Area:         updateProjectOpts.area,
		AppendNotes:  updateProjectOpts.appendNotes,
		PrependNotes: updateProjectOpts.prependNotes,
		Completed:    updateProjectOpts.completed,
		Canceled:     updateProjectOpts.canceled,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
