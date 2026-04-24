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
	title          string
	notes          string
	when           string
	deadline       string
	tags           string
	checklist      string
	list           string
	listID         string
	heading        string
	headingID      string
	completed      bool
	canceled       bool
	showQuickEntry bool
	creationDate   string
	completionDate string
	reveal         bool
	xSuccess       string
	xError         string
	xSource        string
}

func init() {
	addCmd.Flags().StringVar(&addOpts.title, "title", "", "to-do title (required)")
	addCmd.Flags().StringVar(&addOpts.notes, "notes", "", "to-do notes")
	addCmd.Flags().StringVar(&addOpts.when, "when", "", "when to start (today, tomorrow, evening, anytime, someday, or date)")
	addCmd.Flags().StringVar(&addOpts.deadline, "deadline", "", "deadline (yyyy-mm-dd)")
	addCmd.Flags().StringVar(&addOpts.tags, "tags", "", "comma-separated tags")
	addCmd.Flags().StringVar(&addOpts.checklist, "checklist", "", "comma-separated checklist items")
	addCmd.Flags().StringVar(&addOpts.list, "list", "", "project or area name")
	addCmd.Flags().StringVar(&addOpts.listID, "list-id", "", "project or area UUID (takes precedence over --list)")
	addCmd.Flags().StringVar(&addOpts.heading, "heading", "", "heading name within project")
	addCmd.Flags().StringVar(&addOpts.headingID, "heading-id", "", "heading UUID (takes precedence over --heading)")
	addCmd.Flags().BoolVar(&addOpts.completed, "completed", false, "mark as completed")
	addCmd.Flags().BoolVar(&addOpts.canceled, "canceled", false, "mark as canceled")
	addCmd.Flags().BoolVar(&addOpts.showQuickEntry, "show-quick-entry", false, "open Things Quick Entry pre-filled instead of saving directly")
	addCmd.Flags().StringVar(&addOpts.creationDate, "creation-date", "", "ISO8601 creation date override")
	addCmd.Flags().StringVar(&addOpts.completionDate, "completion-date", "", "ISO8601 completion date override")
	addCmd.Flags().BoolVar(&addOpts.reveal, "reveal", false, "navigate to the new item in Things")
	addCmd.Flags().StringVar(&addOpts.xSuccess, "x-success", "", "x-callback-url on success")
	addCmd.Flags().StringVar(&addOpts.xError, "x-error", "", "x-callback-url on error")
	addCmd.Flags().StringVar(&addOpts.xSource, "x-source", "", "x-callback-url source app name")
	addCmd.MarkFlagRequired("title")
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	err := thingsWriter.Add(writer.AddOpts{
		Title:          addOpts.title,
		Notes:          addOpts.notes,
		When:           addOpts.when,
		Deadline:       addOpts.deadline,
		Tags:           addOpts.tags,
		Checklist:      addOpts.checklist,
		List:           addOpts.list,
		ListID:         addOpts.listID,
		Heading:        addOpts.heading,
		HeadingID:      addOpts.headingID,
		Completed:      addOpts.completed,
		Canceled:       addOpts.canceled,
		ShowQuickEntry: addOpts.showQuickEntry,
		CreationDate:   addOpts.creationDate,
		CompletionDate: addOpts.completionDate,
		Reveal:         addOpts.reveal,
		XSuccess:       addOpts.xSuccess,
		XError:         addOpts.xError,
		XSource:        addOpts.xSource,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}
