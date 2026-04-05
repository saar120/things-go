package reader

import (
	"fmt"
	"strings"
)

// ListOpts holds filter options for list commands.
type ListOpts struct {
	Tag       string
	ProjectID string
	AreaID    string
	Recursive bool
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

func todoLoopScript(source string) string {
	return fmt.Sprintf(`tell application "Things3"
	set output to "["
	set todoList to %s
	set isFirst to true
	repeat with t in todoList
		if not isFirst then set output to output & ","
		set output to output & (_private_experimental_ json of t)
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`, source)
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
		return `tell application "Things3"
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
			set todoOutput to todoOutput & (_private_experimental_ json of t)
			set todoFirst to false
		end repeat
		set areaJSON to areaJSON & ",\"todos\":[" & todoOutput & "]}"
		set output to output & areaJSON
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`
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
		return `tell application "Things3"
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
			set todoOutput to todoOutput & (_private_experimental_ json of t)
			set todoFirst to false
		end repeat
		if length of todoOutput > 0 then
			set projJSON to text 1 thru -2 of projJSON & ",\"todos\":[" & todoOutput & "]}"
		end if
		set output to output & projJSON
		set isFirst to false
	end repeat
	set output to output & "]"
end tell
return output`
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
func GetScript(id string) string {
	eid := escapeAppleScript(id)
	return fmt.Sprintf(`tell application "Things3"
	try
		return _private_experimental_ json of to do id "%s"
	on error
		try
			return _private_experimental_ json of project id "%s"
		on error
			error "not found"
		end try
	end try
end tell`, eid, eid)
}

// SearchScript generates AppleScript to search tasks by name.
func SearchScript(query string) string {
	return todoLoopScript(fmt.Sprintf(`to dos whose name contains "%s"`, escapeAppleScript(query)))
}
