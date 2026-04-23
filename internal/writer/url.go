package writer

import (
	"net/url"
	"strings"
)

// commonWriteOpts holds fields shared by add/add-project/update/update-project
// (x-callback URLs, creation/completion dates).
type commonWriteOpts struct {
	CreationDate   string // creation-date (ISO8601)
	CompletionDate string // completion-date (ISO8601)
	Reveal         bool   // reveal
	XSuccess       string // x-success
	XError         string // x-error
	XSource        string // x-source
}

type AddOpts struct {
	Title          string
	Notes          string
	When           string
	Deadline       string
	Tags           string
	Checklist      string
	List           string
	ListID         string
	Heading        string
	HeadingID      string
	Completed      bool
	Canceled       bool
	ShowQuickEntry bool
	CreationDate   string
	CompletionDate string
	Reveal         bool
	XSuccess       string
	XError         string
	XSource        string
}

type AddProjectOpts struct {
	Title          string
	Notes          string
	When           string
	Deadline       string
	Tags           string
	Area           string
	AreaID         string
	Todos          string
	Completed      bool
	Canceled       bool
	CreationDate   string
	CompletionDate string
	Reveal         bool
	XSuccess       string
	XError         string
	XSource        string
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
	ListID           string
	Heading          string
	HeadingID        string
	AppendNotes      string
	PrependNotes     string
	Completed        bool
	Canceled         bool
	CreationDate     string
	CompletionDate   string
	Reveal           bool
	XSuccess         string
	XError           string
	XSource          string
	// Clear holds parameter names whose existing value should be cleared.
	// Valid entries: when, deadline, tags, notes, list, heading, checklist.
	Clear []string
}

type UpdateProjectOpts struct {
	ID             string
	AuthToken      string
	Title          string
	Notes          string
	When           string
	Deadline       string
	Tags           string
	AddTags        string
	Area           string
	AreaID         string
	AppendNotes    string
	PrependNotes   string
	Completed      bool
	Canceled       bool
	CreationDate   string
	CompletionDate string
	Reveal         bool
	XSuccess       string
	XError         string
	XSource        string
	// Clear holds parameter names whose existing value should be cleared.
	// Valid entries: when, deadline, tags, notes, area.
	Clear []string
}

// ShowOpts controls the things:///show command.
type ShowOpts struct {
	// ID takes precedence over Query.
	ID     string
	Query  string
	Filter string // comma-separated tag titles
}

// AddJSONOpts drives the things:///add-json command.
type AddJSONOpts struct {
	Data      string // raw JSON payload (array of containers)
	AuthToken string // required if any item uses operation=update
	Reveal    bool
	XSuccess  string
	XError    string
	XSource   string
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

// addCallbacks adds x-success/x-error/x-source parameters.
func addCallbacks(q url.Values, xSuccess, xError, xSource string) {
	addParam(q, "x-success", xSuccess)
	addParam(q, "x-error", xError)
	addParam(q, "x-source", xSource)
}

// addCommonDates adds creation-date, completion-date, and reveal.
func addCommonDates(q url.Values, creation, completion string, reveal bool) {
	addParam(q, "creation-date", creation)
	addParam(q, "completion-date", completion)
	addBoolParam(q, "reveal", reveal)
}

// addClearParams emits <key>= for each requested field, which Things interprets
// as "clear this value".
func addClearParams(raw []string, allowed map[string]string) string {
	if len(raw) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, name := range raw {
		key, ok := allowed[strings.ToLower(strings.TrimSpace(name))]
		if !ok {
			continue
		}
		sb.WriteByte('&')
		sb.WriteString(key)
		sb.WriteByte('=')
	}
	return sb.String()
}

var updateClearFields = map[string]string{
	"when":      "when",
	"deadline":  "deadline",
	"tags":      "tags",
	"notes":     "notes",
	"list":      "list",
	"heading":   "heading",
	"checklist": "checklist-items",
}

var updateProjectClearFields = map[string]string{
	"when":     "when",
	"deadline": "deadline",
	"tags":     "tags",
	"notes":    "notes",
	"area":     "area",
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
	addParam(q, "list-id", opts.ListID)
	addParam(q, "heading", opts.Heading)
	addParam(q, "heading-id", opts.HeadingID)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	addBoolParam(q, "show-quick-entry", opts.ShowQuickEntry)
	addCommonDates(q, opts.CreationDate, opts.CompletionDate, opts.Reveal)
	addCallbacks(q, opts.XSuccess, opts.XError, opts.XSource)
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
	addParam(q, "area-id", opts.AreaID)
	if opts.Todos != "" {
		q.Set("to-dos", commaSepToNewlines(opts.Todos))
	}
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	addCommonDates(q, opts.CreationDate, opts.CompletionDate, opts.Reveal)
	addCallbacks(q, opts.XSuccess, opts.XError, opts.XSource)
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
	addParam(q, "list-id", opts.ListID)
	addParam(q, "heading", opts.Heading)
	addParam(q, "heading-id", opts.HeadingID)
	addParam(q, "append-notes", opts.AppendNotes)
	addParam(q, "prepend-notes", opts.PrependNotes)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	addCommonDates(q, opts.CreationDate, opts.CompletionDate, opts.Reveal)
	addCallbacks(q, opts.XSuccess, opts.XError, opts.XSource)
	return "things:///update?" + encodeQuery(q) + addClearParams(opts.Clear, updateClearFields)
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
	addParam(q, "area-id", opts.AreaID)
	addParam(q, "append-notes", opts.AppendNotes)
	addParam(q, "prepend-notes", opts.PrependNotes)
	addBoolParam(q, "completed", opts.Completed)
	addBoolParam(q, "canceled", opts.Canceled)
	addCommonDates(q, opts.CreationDate, opts.CompletionDate, opts.Reveal)
	addCallbacks(q, opts.XSuccess, opts.XError, opts.XSource)
	return "things:///update-project?" + encodeQuery(q) + addClearParams(opts.Clear, updateProjectClearFields)
}

// BuildShowURL returns the things:///show URL.
// It accepts a bare ID/list name (for backward compatibility) or ShowOpts.
func BuildShowURL(arg interface{}) string {
	var opts ShowOpts
	switch v := arg.(type) {
	case string:
		opts.ID = v
	case ShowOpts:
		opts = v
	}
	q := url.Values{}
	if opts.ID != "" {
		q.Set("id", opts.ID)
	} else if opts.Query != "" {
		q.Set("query", opts.Query)
	}
	addParam(q, "filter", opts.Filter)
	return "things:///show?" + encodeQuery(q)
}

// BuildAddJSONURL wraps things:///add-json.
func BuildAddJSONURL(opts AddJSONOpts) string {
	q := url.Values{}
	q.Set("data", opts.Data)
	addParam(q, "auth-token", opts.AuthToken)
	addBoolParam(q, "reveal", opts.Reveal)
	addCallbacks(q, opts.XSuccess, opts.XError, opts.XSource)
	return "things:///add-json?" + encodeQuery(q)
}
