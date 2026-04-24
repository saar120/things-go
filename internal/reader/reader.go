package reader

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"strings"

	"github.com/saaramrani/things-go/internal/model"
)

// Executor runs an AppleScript and returns stdout.
type Executor interface {
	Run(script string) (string, error)
}

// OSAExecutor runs AppleScript via osascript.
type OSAExecutor struct{}

func (o *OSAExecutor) Run(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Reader reads Things 3 data via AppleScript.
type Reader struct {
	exec Executor
}

func NewReader(exec Executor) *Reader {
	return &Reader{exec: exec}
}

func NewDefaultReader() *Reader {
	return &Reader{exec: &OSAExecutor{}}
}

func (r *Reader) ListTodos(target string, opts ListOpts) ([]model.Todo, error) {
	script := ListScript(target, opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.TodosFromAppleScriptJSON([]byte(output))
}

func (r *Reader) ListAreas(opts ListOpts) ([]model.Area, error) {
	script := ListScript("areas", opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var areas []model.Area
	if err := json.Unmarshal([]byte(output), &areas); err != nil {
		return nil, err
	}
	return areas, nil
}

func (r *Reader) ListProjects(opts ListOpts) ([]model.Project, error) {
	script := ListScript("projects", opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var projects []model.Project
	if err := json.Unmarshal([]byte(output), &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *Reader) ListTags() ([]model.Tag, error) {
	script := ListScript("tags", ListOpts{})
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var tags []model.Tag
	if err := json.Unmarshal([]byte(output), &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

// ListHeadings returns the headings of a given project.
func (r *Reader) ListHeadings(projectID string) ([]model.Heading, error) {
	script := HeadingsScript(projectID)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.HeadingsFromAppleScriptJSON([]byte(output))
}

// ListTodosUnderHeading returns the to-dos under a given heading.
func (r *Reader) ListTodosUnderHeading(headingID string) ([]model.Todo, error) {
	script := TodosUnderHeadingScript(headingID)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.TodosFromAppleScriptJSON([]byte(output))
}

func (r *Reader) GetTodo(id string) (model.Todo, error) {
	script := GetScript(id)
	output, err := r.exec.Run(script)
	if err != nil {
		return model.Todo{}, err
	}
	return model.TodoFromAppleScriptJSON([]byte(output))
}

// Get returns a single item (to-do, project, or heading) as a generic JSON map.
// Use this to preserve entity-specific fields (projects have todos/headings,
// headings have archived etc.).
func (r *Reader) Get(id string) (map[string]interface{}, error) {
	script := GetScript(id)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(output), &m); err != nil {
		return nil, err
	}
	// Things' tagNames is a comma-separated string; flatten it to a tags array
	// for consistency with List/Search output.
	if raw, ok := m["tagNames"].(string); ok {
		tags := []string{}
		for _, p := range strings.Split(raw, ",") {
			if t := strings.TrimSpace(p); t != "" {
				tags = append(tags, t)
			}
		}
		m["tags"] = tags
		delete(m, "tagNames")
	}
	return m, nil
}

// GetHeading fetches a single heading by ID.
func (r *Reader) GetHeading(id string) (model.Heading, error) {
	script := GetHeadingScript(id)
	output, err := r.exec.Run(script)
	if err != nil {
		return model.Heading{}, err
	}
	return model.HeadingFromAppleScriptJSON([]byte(output))
}

// SearchTodos is the legacy name-only search.
func (r *Reader) SearchTodos(query string) ([]model.Todo, error) {
	script := SearchScript(query)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.TodosFromAppleScriptJSON([]byte(output))
}

// SearchResult bundles matches across entity types.
type SearchResult struct {
	Todos    []model.Todo    `json:"todos,omitempty"`
	Projects []model.Project `json:"projects,omitempty"`
	Headings []model.Heading `json:"headings,omitempty"`
}

// Search performs a search across the requested entity types with filters.
// If opts.Query starts with "re:" we skip AppleScript matching for the name
// field and filter in Go with regexp; we still use AppleScript for scope
// selection (project/area/list/tag/status).
func (r *Reader) Search(opts SearchOpts) (SearchResult, error) {
	in := NormalizeSearchIn(opts.In)
	result := SearchResult{}

	regexMode := strings.HasPrefix(opts.Query, "re:")
	var re *regexp.Regexp
	searchOpts := opts
	if regexMode {
		pattern := strings.TrimPrefix(opts.Query, "re:")
		flags := "(?i)"
		if opts.CaseSensitive {
			flags = ""
		}
		compiled, err := regexp.Compile(flags + pattern)
		if err != nil {
			return result, err
		}
		re = compiled
		// For regex mode, fetch all candidates in scope (empty query matches everything).
		searchOpts.Query = ""
		searchOpts.Exact = false
		searchOpts.InNotes = false
	}

	for _, kind := range in {
		switch kind {
		case "todos":
			script := SearchTodosScript(searchOpts)
			out, err := r.exec.Run(script)
			if err != nil {
				return result, err
			}
			todos, err := model.TodosFromAppleScriptJSON([]byte(out))
			if err != nil {
				return result, err
			}
			if regexMode {
				todos = filterTodosByRegex(todos, re, opts.InNotes)
			}
			result.Todos = todos
		case "projects":
			script := SearchProjectsScript(searchOpts)
			out, err := r.exec.Run(script)
			if err != nil {
				return result, err
			}
			var projs []model.Project
			if err := json.Unmarshal([]byte(out), &projs); err != nil {
				return result, err
			}
			if regexMode {
				projs = filterProjectsByRegex(projs, re, opts.InNotes)
			}
			result.Projects = projs
		case "headings":
			script := SearchHeadingsScript(searchOpts)
			out, err := r.exec.Run(script)
			if err != nil {
				return result, err
			}
			hs, err := model.HeadingsFromAppleScriptJSON([]byte(out))
			if err != nil {
				return result, err
			}
			if regexMode {
				hs = filterHeadingsByRegex(hs, re)
			}
			result.Headings = hs
		}
	}
	return result, nil
}

func filterTodosByRegex(todos []model.Todo, re *regexp.Regexp, inNotes bool) []model.Todo {
	out := make([]model.Todo, 0, len(todos))
	for _, t := range todos {
		if re.MatchString(t.Name) || (inNotes && re.MatchString(t.Notes)) {
			out = append(out, t)
		}
	}
	return out
}

func filterProjectsByRegex(projs []model.Project, re *regexp.Regexp, inNotes bool) []model.Project {
	out := make([]model.Project, 0, len(projs))
	for _, p := range projs {
		if re.MatchString(p.Name) || (inNotes && re.MatchString(p.Notes)) {
			out = append(out, p)
		}
	}
	return out
}

func filterHeadingsByRegex(hs []model.Heading, re *regexp.Regexp) []model.Heading {
	out := make([]model.Heading, 0, len(hs))
	for _, h := range hs {
		if re.MatchString(h.Name) {
			out = append(out, h)
		}
	}
	return out
}
