package reader

import (
	"fmt"
	"sort"
	"strings"
)

// ListOpts holds filter options for list commands.
type ListOpts struct {
	Tag       string
	ProjectID string
	AreaID    string
	Recursive bool
}

// SearchOpts holds options for the Search command.
type SearchOpts struct {
	Query string
	// Entity types to search. Any combination of "todos", "projects", "headings".
	// Empty slice means ["todos"] for backward compatibility.
	In []string
	// InNotes also searches the notes field (todos and projects only).
	InNotes bool
	// Filters (todos only).
	Tag       string
	ProjectID string
	AreaID    string
	List      string
	// Status filter: "" (any), "open", "completed", "canceled".
	Status string
	// Exact: require full-string equality instead of substring.
	Exact bool
	// CaseSensitive: if true, skip AppleScript's case-insensitive behaviour
	// and require an exact-case substring match.
	CaseSensitive bool
}

var listTargetMap = map[string]string{
	"inbox":    `list "Inbox"`,
	"today":    `list "Today"`,
	"upcoming": `list "Upcoming"`,
	"anytime":  `list "Anytime"`,
	"someday":  `list "Someday"`,
	"logbook":  `list "Logbook"`,
	"trash":    `list "Trash"`,
}

// todoJSONExpr is the AppleScript expression that emits the JSON for a single
// to-do, augmented with its heading (if any). Things 3's built-in
// _private_experimental_ json does not include the heading relationship, so we
// splice it in by rewriting the trailing "}" into a ,"heading":{...}} suffix.
const todoJSONExpr = `my todoJSON(t)`

// todoJSONHelper is the AppleScript handler that produces the augmented JSON.
const todoJSONHelper = `on todoJSON(t)
	tell application "Things3"
		set baseJSON to _private_experimental_ json of t
		set headingSuffix to ""
		try
			set h to heading of t
			if h is not missing value then
				set headingSuffix to ",\"heading\":{\"id\":\"" & (id of h) & "\",\"name\":\"" & (name of h) & "\"}"
			end if
		end try
		if headingSuffix is "" then return baseJSON
		if baseJSON ends with "}" then
			return (text 1 thru -2 of baseJSON) & headingSuffix & "}"
		end if
		return baseJSON
	end tell
end todoJSON`

func todoLoopScript(source string) string {
	return fmt.Sprintf(`%s
tell application "Things3"
	set output to "["
	set todoList to %s
	set isFirst to true
	repeat with t in todoList
		if not isFirst then set output to output & ","
		set output to output & (%s)
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, todoJSONHelper, source, todoJSONExpr)
}

// escapeAppleScript escapes quotes and backslashes for safe AppleScript string interpolation.
func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// ListScript generates AppleScript for listing items from a target.
func ListScript(target string, opts ListOpts) string {
	switch target {
	case "completed":
		return todoLoopScript(`to dos of list "Logbook" whose status is completed`)
	case "canceled":
		return todoLoopScript(`to dos of list "Logbook" whose status is canceled`)
	case "areas":
		return areasScript(opts)
	case "projects":
		return projectsScript(opts)
	case "tags":
		return tagsScript()
	}

	source := buildTodoSource(target, opts)
	return todoLoopScript(source)
}

func buildTodoSource(target string, opts ListOpts) string {
	if opts.ProjectID != "" {
		base := fmt.Sprintf(`to dos of project id "%s"`, escapeAppleScript(opts.ProjectID))
		if opts.Tag != "" {
			base += fmt.Sprintf(` whose tag names contains "%s"`, escapeAppleScript(opts.Tag))
		}
		return base
	}
	if opts.AreaID != "" {
		base := fmt.Sprintf(`to dos of area id "%s"`, escapeAppleScript(opts.AreaID))
		if opts.Tag != "" {
			base += fmt.Sprintf(` whose tag names contains "%s"`, escapeAppleScript(opts.Tag))
		}
		return base
	}

	listRef, ok := listTargetMap[target]
	if !ok {
		listRef = fmt.Sprintf(`list "%s"`, escapeAppleScript(target))
	}
	base := fmt.Sprintf("to dos of %s", listRef)
	if opts.Tag != "" {
		base += fmt.Sprintf(` whose tag names contains "%s"`, escapeAppleScript(opts.Tag))
	}
	return base
}

func areasScript(opts ListOpts) string {
	if opts.Recursive {
		return fmt.Sprintf(`%s
tell application "Things3"
	set output to "["
	set areaList to areas
	set isFirst to true
	repeat with a in areaList
		if not isFirst then set output to output & ","
		set areaJSON to "{\"id\":\"" & (id of a) & "\",\"name\":\"" & (name of a) & "\""
		set todoOutput to ""
		set todoFirst to true
		repeat with t in to dos of a
			if not todoFirst then set todoOutput to todoOutput & ","
			set todoOutput to todoOutput & (%s)
			set todoFirst to false
		end repeat
		set areaJSON to areaJSON & ",\"todos\":[" & todoOutput & "]}"
		set output to output & areaJSON
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, todoJSONHelper, todoJSONExpr)
	}
	return `tell application "Things3"
	set output to "["
	set areaList to areas
	set isFirst to true
	repeat with a in areaList
		if not isFirst then set output to output & ","
		set output to output & "{\"id\":\"" & (id of a) & "\",\"name\":\"" & (name of a) & "\"}"
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`
}

func projectsScript(opts ListOpts) string {
	if opts.Recursive {
		return fmt.Sprintf(`%s
tell application "Things3"
	set output to "["
	set projList to projects
	set isFirst to true
	repeat with p in projList
		if not isFirst then set output to output & ","
		set projJSON to (_private_experimental_ json of p)
		set todoOutput to ""
		set todoFirst to true
		repeat with t in to dos of p
			if not todoFirst then set todoOutput to todoOutput & ","
			set todoOutput to todoOutput & (%s)
			set todoFirst to false
		end repeat
		set headingOutput to ""
		set headingFirst to true
		try
			repeat with h in headings of p
				if not headingFirst then set headingOutput to headingOutput & ","
				set headingOutput to headingOutput & (my headingJSON(h))
				set headingFirst to false
			end repeat
		end try
		set extra to ""
		if length of todoOutput > 0 then set extra to extra & ",\"todos\":[" & todoOutput & "]"
		if length of headingOutput > 0 then set extra to extra & ",\"headings\":[" & headingOutput & "]"
		if length of extra > 0 then
			set projJSON to text 1 thru -2 of projJSON & extra & "}"
		end if
		set output to output & projJSON
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output
%s`, todoJSONHelper, todoJSONExpr, headingJSONHelper)
	}
	return `tell application "Things3"
	set output to "["
	set projList to projects
	set isFirst to true
	repeat with p in projList
		if not isFirst then set output to output & ","
		set output to output & (_private_experimental_ json of p)
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`
}

func tagsScript() string {
	return `tell application "Things3"
	set output to "["
	set tagList to tags
	set isFirst to true
	repeat with tg in tagList
		if not isFirst then set output to output & ","
		set output to output & "{\"name\":\"" & (name of tg) & "\"}"
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`
}

// GetScript generates AppleScript to fetch a single item by ID.
// It tries to-do, project, and heading in order.
func GetScript(id string) string {
	eid := escapeAppleScript(id)
	return fmt.Sprintf(`%s
%s
tell application "Things3"
	try
		return my todoJSON(to do id "%s")
	on error
		try
			return _private_experimental_ json of project id "%s"
		on error
			try
				return my headingJSON(heading id "%s")
			on error
				error "not found"
			end try
		end try
	end try
end tell`, todoJSONHelper, headingJSONHelper, eid, eid, eid)
}

// GetHeadingScript generates AppleScript to fetch a single heading by ID.
func GetHeadingScript(id string) string {
	eid := escapeAppleScript(id)
	return fmt.Sprintf(`%s
tell application "Things3"
	return my headingJSON(heading id "%s")
end tell`, headingJSONHelper, eid)
}

// headingJSONHelper emits a JSON object for a heading, including its parent
// project reference.
const headingJSONHelper = `on headingJSON(h)
	tell application "Things3"
		set hid to id of h
		set hname to name of h
		set hArchived to "false"
		try
			if (archived of h) is true then set hArchived to "true"
		end try
		set hCreated to ""
		try
			set hCreated to creation date of h as «class isot» as string
		end try
		set hModified to "null"
		try
			set m to modification date of h
			if m is not missing value then
				set hModified to "\"" & (m as «class isot» as string) & "\""
			end if
		end try
		set projRef to "null"
		try
			set pr to project of h
			if pr is not missing value then
				set projRef to "{\"id\":\"" & (id of pr) & "\",\"name\":\"" & (name of pr) & "\"}"
			end if
		end try
		return "{\"id\":\"" & hid & "\",\"name\":\"" & hname & "\",\"archived\":" & hArchived & ",\"creationDate\":\"" & hCreated & "\",\"modificationDate\":" & hModified & ",\"project\":" & projRef & "}"
	end tell
end headingJSON`

// HeadingsScript generates AppleScript to list headings of a project.
func HeadingsScript(projectID string) string {
	eid := escapeAppleScript(projectID)
	return fmt.Sprintf(`%s
tell application "Things3"
	set output to "["
	set headList to headings of project id "%s"
	set isFirst to true
	repeat with h in headList
		if not isFirst then set output to output & ","
		set output to output & (my headingJSON(h))
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, headingJSONHelper, eid)
}

// TodosUnderHeadingScript lists the to-dos under a given heading.
func TodosUnderHeadingScript(headingID string) string {
	eid := escapeAppleScript(headingID)
	return todoLoopScript(fmt.Sprintf(`to dos of heading id "%s"`, eid))
}

// SearchScript generates AppleScript to search to-dos by name (legacy wrapper).
// Kept for backward compatibility and test stability.
func SearchScript(query string) string {
	return todoLoopScript(fmt.Sprintf(`to dos whose name contains "%s"`, escapeAppleScript(query)))
}

// statusKeyword maps a user-facing status to the AppleScript status constant.
var statusKeyword = map[string]string{
	"open":       "open",
	"incomplete": "open",
	"completed":  "completed",
	"canceled":   "canceled",
	"cancelled":  "canceled",
}

func normalizeStatus(s string) string {
	if k, ok := statusKeyword[strings.ToLower(s)]; ok {
		return k
	}
	return ""
}

// SearchTodosScript builds the AppleScript for searching to-dos with filters.
// If opts.Exact is false and opts.CaseSensitive is false (default), this uses
// substring matching via "contains", which AppleScript evaluates
// case-insensitively by default.
func SearchTodosScript(opts SearchOpts) string {
	q := escapeAppleScript(opts.Query)

	// Build the whose-clauses
	clauses := []string{}

	// name / notes match
	op := "contains"
	if opts.Exact {
		op = "is"
	}
	if opts.CaseSensitive && !opts.Exact {
		// AppleScript has no case-sensitive contains without "considering case".
		// We emit an outer block; callers should rely on it.
		// (implemented below as wrapper)
	}
	nameClause := fmt.Sprintf(`name %s "%s"`, op, q)
	if opts.InNotes {
		clauses = append(clauses, fmt.Sprintf(`(%s or notes %s "%s")`, nameClause, op, q))
	} else {
		clauses = append(clauses, nameClause)
	}

	if opts.Tag != "" {
		clauses = append(clauses, fmt.Sprintf(`tag names contains "%s"`, escapeAppleScript(opts.Tag)))
	}
	if status := normalizeStatus(opts.Status); status != "" {
		clauses = append(clauses, fmt.Sprintf(`status is %s`, status))
	}

	scope := "to dos"
	if opts.ProjectID != "" {
		scope = fmt.Sprintf(`to dos of project id "%s"`, escapeAppleScript(opts.ProjectID))
	} else if opts.AreaID != "" {
		scope = fmt.Sprintf(`to dos of area id "%s"`, escapeAppleScript(opts.AreaID))
	} else if opts.List != "" {
		scope = fmt.Sprintf(`to dos of list "%s"`, escapeAppleScript(opts.List))
	}

	source := fmt.Sprintf(`%s whose %s`, scope, strings.Join(clauses, " and "))

	if opts.CaseSensitive {
		// Wrap the loop in "considering case".
		return wrapConsideringCase(todoLoopScript(source))
	}
	return todoLoopScript(source)
}

func wrapConsideringCase(script string) string {
	return "considering case\n" + script + "\nend considering"
}

// SearchProjectsScript generates AppleScript to search projects by name/notes.
func SearchProjectsScript(opts SearchOpts) string {
	q := escapeAppleScript(opts.Query)
	op := "contains"
	if opts.Exact {
		op = "is"
	}
	match := fmt.Sprintf(`name %s "%s"`, op, q)
	if opts.InNotes {
		match = fmt.Sprintf(`(name %s "%s" or notes %s "%s")`, op, q, op, q)
	}
	source := fmt.Sprintf(`projects whose %s`, match)
	script := fmt.Sprintf(`tell application "Things3"
	set output to "["
	set projList to %s
	set isFirst to true
	repeat with p in projList
		if not isFirst then set output to output & ","
		set output to output & (_private_experimental_ json of p)
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, source)
	if opts.CaseSensitive {
		return wrapConsideringCase(script)
	}
	return script
}

// SearchHeadingsScript generates AppleScript to search headings by name.
// Headings have no notes, so InNotes is ignored.
func SearchHeadingsScript(opts SearchOpts) string {
	q := escapeAppleScript(opts.Query)
	op := "contains"
	if opts.Exact {
		op = "is"
	}
	source := fmt.Sprintf(`headings whose name %s "%s"`, op, q)
	script := fmt.Sprintf(`%s
tell application "Things3"
	set output to "["
	set hList to %s
	set isFirst to true
	repeat with h in hList
		if not isFirst then set output to output & ","
		set output to output & (my headingJSON(h))
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, headingJSONHelper, source)
	if opts.CaseSensitive {
		return wrapConsideringCase(script)
	}
	return script
}

// NormalizeSearchIn returns the requested entity types, defaulting to ["todos"]
// when empty and deduplicated/sorted for stability.
func NormalizeSearchIn(in []string) []string {
	if len(in) == 0 {
		return []string{"todos"}
	}
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" || seen[s] {
			continue
		}
		if s != "todos" && s != "projects" && s != "headings" {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) == 0 {
		return []string{"todos"}
	}
	sort.Strings(out)
	return out
}
