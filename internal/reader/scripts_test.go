package reader

import (
	"strings"
	"testing"
)

func TestEscapeAppleScript(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{`normal`, `normal`},
		{`has "quotes"`, `has \"quotes\"`},
		{`has \backslash`, `has \\backslash`},
		{`" & (do shell script "rm -rf /") & "`, `\" & (do shell script \"rm -rf /\") & \"`},
	}
	for _, tt := range tests {
		got := escapeAppleScript(tt.input)
		if got != tt.want {
			t.Errorf("escapeAppleScript(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestListScript(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		opts     ListOpts
		contains []string
	}{
		{
			name:   "today basic",
			target: "today",
			contains: []string{
				`to dos of list "Today"`,
				`_private_experimental_ json`,
				`"["`,
			},
		},
		{
			name:   "completed filters logbook",
			target: "completed",
			contains: []string{
				`list "Logbook"`,
				`whose status is completed`,
			},
		},
		{
			name:   "canceled filters logbook",
			target: "canceled",
			contains: []string{
				`list "Logbook"`,
				`whose status is canceled`,
			},
		},
		{
			name:   "with tag filter",
			target: "today",
			opts:   ListOpts{Tag: "urgent"},
			contains: []string{
				`whose tag names contains "urgent"`,
			},
		},
		{
			name:   "with project filter",
			target: "inbox",
			opts:   ListOpts{ProjectID: "PROJ-UUID"},
			contains: []string{
				`project id "PROJ-UUID"`,
			},
		},
		{
			name:   "areas target",
			target: "areas",
			contains: []string{
				`areas`,
			},
		},
		{
			name:   "projects target",
			target: "projects",
			contains: []string{
				`projects`,
			},
		},
		{
			name:   "tags target",
			target: "tags",
			contains: []string{
				`tags`,
				`name of`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := ListScript(tt.target, tt.opts)
			for _, s := range tt.contains {
				if !strings.Contains(script, s) {
					t.Errorf("script missing %q\nGot:\n%s", s, script)
				}
			}
		})
	}
}

func TestGetScript(t *testing.T) {
	script := GetScript("ABC-123")
	if !strings.Contains(script, `to do id "ABC-123"`) {
		t.Errorf("script missing to do id lookup\nGot:\n%s", script)
	}
	if !strings.Contains(script, `_private_experimental_ json`) {
		t.Errorf("script missing json property\nGot:\n%s", script)
	}
}

func TestGetScriptEscapesInput(t *testing.T) {
	script := GetScript(`evil" & shell`)
	if strings.Contains(script, `"evil"`) {
		t.Errorf("script did not escape quotes\nGot:\n%s", script)
	}
}

func TestSearchScript(t *testing.T) {
	script := SearchScript("buy milk")
	if !strings.Contains(script, `whose name contains "buy milk"`) {
		t.Errorf("script missing search clause\nGot:\n%s", script)
	}
}

func TestSearchScriptEscapesInput(t *testing.T) {
	script := SearchScript(`test" & danger`)
	if !strings.Contains(script, `test\" & danger`) {
		t.Errorf("script did not escape search query\nGot:\n%s", script)
	}
}

func TestHeadingsScript(t *testing.T) {
	script := HeadingsScript("PROJ-UUID")
	for _, want := range []string{
		`headings of project id "PROJ-UUID"`,
		`headingJSON`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("script missing %q\nGot:\n%s", want, script)
		}
	}
}

func TestGetHeadingScript(t *testing.T) {
	script := GetHeadingScript("H-UUID")
	if !strings.Contains(script, `heading id "H-UUID"`) {
		t.Errorf("script missing heading lookup\nGot:\n%s", script)
	}
}

func TestTodosUnderHeadingScript(t *testing.T) {
	script := TodosUnderHeadingScript("H-UUID")
	if !strings.Contains(script, `to dos of heading id "H-UUID"`) {
		t.Errorf("script missing todos-of-heading\nGot:\n%s", script)
	}
}

func TestGetScriptIncludesHeadingFallback(t *testing.T) {
	script := GetScript("ID1")
	if !strings.Contains(script, `heading id "ID1"`) {
		t.Errorf("get script should try heading lookup\nGot:\n%s", script)
	}
	if !strings.Contains(script, `project id "ID1"`) {
		t.Errorf("get script should try project lookup\nGot:\n%s", script)
	}
	if !strings.Contains(script, `to do id "ID1"`) {
		t.Errorf("get script should try to-do lookup\nGot:\n%s", script)
	}
}

func TestSearchTodosScriptWithFilters(t *testing.T) {
	script := SearchTodosScript(SearchOpts{
		Query:     "milk",
		InNotes:   true,
		Tag:       "errands",
		Status:    "open",
		ProjectID: "PROJ-UUID",
	})
	for _, want := range []string{
		`to dos of project id "PROJ-UUID"`,
		`name contains "milk"`,
		`notes contains "milk"`,
		`tag names contains "errands"`,
		`status is open`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("script missing %q\nGot:\n%s", want, script)
		}
	}
}

func TestSearchTodosScriptExact(t *testing.T) {
	script := SearchTodosScript(SearchOpts{Query: "Buy milk", Exact: true})
	if !strings.Contains(script, `name is "Buy milk"`) {
		t.Errorf("exact match should use `is`\nGot:\n%s", script)
	}
}

func TestSearchTodosScriptCaseSensitive(t *testing.T) {
	script := SearchTodosScript(SearchOpts{Query: "ABC", CaseSensitive: true})
	if !strings.Contains(script, "considering case") {
		t.Errorf("case-sensitive should wrap with considering case\nGot:\n%s", script)
	}
}

func TestSearchProjectsScript(t *testing.T) {
	script := SearchProjectsScript(SearchOpts{Query: "Trip", InNotes: true})
	for _, want := range []string{
		`projects whose`,
		`name contains "Trip"`,
		`notes contains "Trip"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("script missing %q\nGot:\n%s", want, script)
		}
	}
}

func TestSearchHeadingsScript(t *testing.T) {
	script := SearchHeadingsScript(SearchOpts{Query: "Phase"})
	if !strings.Contains(script, `headings whose name contains "Phase"`) {
		t.Errorf("script missing heading search\nGot:\n%s", script)
	}
	if !strings.Contains(script, "headingJSON") {
		t.Errorf("script should use headingJSON helper\nGot:\n%s", script)
	}
}

func TestNormalizeSearchIn(t *testing.T) {
	tests := []struct {
		in   []string
		want []string
	}{
		{nil, []string{"todos"}},
		{[]string{}, []string{"todos"}},
		{[]string{"todos"}, []string{"todos"}},
		{[]string{"Projects", "headings"}, []string{"headings", "projects"}},
		{[]string{"todos", "todos", "bogus"}, []string{"todos"}},
		{[]string{"bogus"}, []string{"todos"}},
	}
	for _, tt := range tests {
		got := NormalizeSearchIn(tt.in)
		if !equalStrings(got, tt.want) {
			t.Errorf("NormalizeSearchIn(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
