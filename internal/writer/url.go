package writer

import (
	"net/url"
	"strings"
)

type AddOpts struct {
	Title     string
	Notes     string
	When      string
	Deadline  string
	Tags      string
	Checklist string
	List      string
	Heading   string
	Completed bool
	Canceled  bool
}

type AddProjectOpts struct {
	Title     string
	Notes     string
	When      string
	Deadline  string
	Tags      string
	Area      string
	Todos     string
	Completed bool
	Canceled  bool
}

type UpdateOpts struct {
	ID               string
	AuthToken        string
	Title            string
	Notes            string
	When             string
	Deadline         string
	Tags             string
	AddTags          string
	Checklist        string
	AppendChecklist  string
	PrependChecklist string
	List             string
	Heading          string
	AppendNotes      string
	PrependNotes     string
	Completed        bool
	Canceled         bool
}

type UpdateProjectOpts struct {
	ID           string
	AuthToken    string
	Title        string
	Notes        string
	When         string
	Deadline     string
	Tags         string
	AddTags      string
	Area         string
	AppendNotes  string
	PrependNotes string
	Completed    bool
	Canceled     bool
}

func addParam(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// encodeQuery encodes url.Values using %20 for spaces instead of +.
// Things URL scheme doesn't decode + as space.
func encodeQuery(q url.Values) string {
	return strings.ReplaceAll(q.Encode(), "+", "%20")
}

func addBoolParam(q url.Values, key string, value bool) {
	if value {
		q.Set(key, "true")
	}
}

func commaSepToNewlines(s string) string {
	parts := strings.Split(s, ",")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return strings.Join(parts, "\n")
}

func BuildAddURL(opts AddOpts) string {
	q := url.Values{}
	addParam(q, "title", opts.Title)
	addParam(q, "notes", opts.Notes)
	addParam(q, "when", opts.When)
	addParam(q, "deadline", opts.Deadline)
	addParam(q, "tags", opts.Tags)
	if opts.Checklist != "" {
		q.Set("checklist-items", commaSepToNewlines(opts.Checklist))
	}
	addParam(q, "list", opts.List)
	addParam(q, "heading", opts.Heading)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	return "things:///add?" + encodeQuery(q)
}

func BuildAddProjectURL(opts AddProjectOpts) string {
	q := url.Values{}
	addParam(q, "title", opts.Title)
	addParam(q, "notes", opts.Notes)
	addParam(q, "when", opts.When)
	addParam(q, "deadline", opts.Deadline)
	addParam(q, "tags", opts.Tags)
	addParam(q, "area", opts.Area)
	if opts.Todos != "" {
		q.Set("to-dos", commaSepToNewlines(opts.Todos))
	}
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	return "things:///add-project?" + encodeQuery(q)
}

func BuildUpdateURL(opts UpdateOpts) string {
	q := url.Values{}
	addParam(q, "id", opts.ID)
	addParam(q, "auth-token", opts.AuthToken)
	addParam(q, "title", opts.Title)
	addParam(q, "notes", opts.Notes)
	addParam(q, "when", opts.When)
	addParam(q, "deadline", opts.Deadline)
	addParam(q, "tags", opts.Tags)
	addParam(q, "add-tags", opts.AddTags)
	if opts.Checklist != "" {
		q.Set("checklist-items", commaSepToNewlines(opts.Checklist))
	}
	if opts.AppendChecklist != "" {
		q.Set("append-checklist-items", commaSepToNewlines(opts.AppendChecklist))
	}
	if opts.PrependChecklist != "" {
		q.Set("prepend-checklist-items", commaSepToNewlines(opts.PrependChecklist))
	}
	addParam(q, "list", opts.List)
	addParam(q, "heading", opts.Heading)
	addParam(q, "append-notes", opts.AppendNotes)
	addParam(q, "prepend-notes", opts.PrependNotes)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	return "things:///update?" + encodeQuery(q)
}

func BuildUpdateProjectURL(opts UpdateProjectOpts) string {
	q := url.Values{}
	addParam(q, "id", opts.ID)
	addParam(q, "auth-token", opts.AuthToken)
	addParam(q, "title", opts.Title)
	addParam(q, "notes", opts.Notes)
	addParam(q, "when", opts.When)
	addParam(q, "deadline", opts.Deadline)
	addParam(q, "tags", opts.Tags)
	addParam(q, "add-tags", opts.AddTags)
	addParam(q, "area", opts.Area)
	addParam(q, "append-notes", opts.AppendNotes)
	addParam(q, "prepend-notes", opts.PrependNotes)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	return "things:///update-project?" + encodeQuery(q)
}

func BuildShowURL(target string) string {
	q := url.Values{}
	q.Set("id", target)
	return "things:///show?" + encodeQuery(q)
}
