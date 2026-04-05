package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/reader"
)

var validTargets = []string{
	"inbox", "today", "upcoming", "anytime", "someday",
	"completed", "canceled", "trash", "logbook",
	"areas", "projects", "tags",
}

var listCmd = &cobra.Command{
	Use:       "list [target]",
	Short:     "List items from a Things 3 view",
	Args:      cobra.ExactArgs(1),
	ValidArgs: validTargets,
	RunE:      runList,
}

var (
	flagTag       string
	flagProjectID string
	flagAreaID    string
	flagRecursive bool
)

func init() {
	listCmd.Flags().StringVar(&flagTag, "tag", "", "filter by tag name")
	listCmd.Flags().StringVar(&flagProjectID, "project", "", "filter by project UUID")
	listCmd.Flags().StringVar(&flagAreaID, "area", "", "filter by area UUID")
	listCmd.Flags().BoolVar(&flagRecursive, "recursive", false, "include nested items")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	target := args[0]

	if !isValidTarget(target) {
		return fmt.Errorf("invalid target %q. Valid targets: %v", target, validTargets)
	}

	opts := reader.ListOpts{
		Tag:       flagTag,
		ProjectID: flagProjectID,
		AreaID:    flagAreaID,
		Recursive: flagRecursive,
	}

	switch target {
	case "areas":
		areas, err := thingsReader.ListAreas(opts)
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, areas)
	case "projects":
		projects, err := thingsReader.ListProjects(opts)
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, projects)
	case "tags":
		tags, err := thingsReader.ListTags()
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, tags)
	default:
		todos, err := thingsReader.ListTodos(target, opts)
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, todos)
	}
}

func isValidTarget(target string) bool {
	for _, t := range validTargets {
		if t == target {
			return true
		}
	}
	return false
}
