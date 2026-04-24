package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/reader"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search tasks, projects, and headings",
	Long: `Search across Things 3. By default searches to-do names only.

Use --in to search projects and/or headings as well. Use --notes to also match
the notes field. Combine with --tag, --project, --area, --list, --status to
narrow results. Prefix the query with "re:" to treat it as a regular expression.`,
	Args: cobra.ExactArgs(1),
	RunE: runSearch,
}

var searchOpts struct {
	in            []string
	notes         bool
	tag           string
	projectID     string
	areaID        string
	list          string
	status        string
	exact         bool
	caseSensitive bool
}

func init() {
	searchCmd.Flags().StringSliceVar(&searchOpts.in, "in", nil, "entity types to search: todos,projects,headings (default: todos)")
	searchCmd.Flags().BoolVar(&searchOpts.notes, "notes", false, "also search the notes field")
	searchCmd.Flags().StringVar(&searchOpts.tag, "tag", "", "filter todos by tag name")
	searchCmd.Flags().StringVar(&searchOpts.projectID, "project", "", "filter todos by project UUID")
	searchCmd.Flags().StringVar(&searchOpts.areaID, "area", "", "filter todos by area UUID")
	searchCmd.Flags().StringVar(&searchOpts.list, "list", "", "filter todos by list name (inbox, today, ...)")
	searchCmd.Flags().StringVar(&searchOpts.status, "status", "", "filter by status: open, completed, canceled")
	searchCmd.Flags().BoolVar(&searchOpts.exact, "exact", false, "require exact match instead of substring")
	searchCmd.Flags().BoolVar(&searchOpts.caseSensitive, "case-sensitive", false, "case-sensitive matching")
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	query := args[0]

	// Backwards-compatible fast path: no flags at all → original behaviour,
	// an array of todos (not an object).
	if len(searchOpts.in) == 0 && !searchOpts.notes && searchOpts.tag == "" &&
		searchOpts.projectID == "" && searchOpts.areaID == "" && searchOpts.list == "" &&
		searchOpts.status == "" && !searchOpts.exact && !searchOpts.caseSensitive &&
		!strings.HasPrefix(query, "re:") {
		todos, err := thingsReader.SearchTodos(query)
		if err != nil {
			return ErrThings(err.Error())
		}
		return printJSON(cmd, todos)
	}

	opts := reader.SearchOpts{
		Query:         query,
		In:            searchOpts.in,
		InNotes:       searchOpts.notes,
		Tag:           searchOpts.tag,
		ProjectID:     searchOpts.projectID,
		AreaID:        searchOpts.areaID,
		List:          searchOpts.list,
		Status:        searchOpts.status,
		Exact:         searchOpts.exact,
		CaseSensitive: searchOpts.caseSensitive,
	}

	result, err := thingsReader.Search(opts)
	if err != nil {
		return ErrThings(err.Error())
	}

	// If only todos were requested, preserve the array-of-todos shape.
	normalized := reader.NormalizeSearchIn(opts.In)
	if len(normalized) == 1 && normalized[0] == "todos" {
		return printJSON(cmd, result.Todos)
	}
	return printJSON(cmd, result)
}
