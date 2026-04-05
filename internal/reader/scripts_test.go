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
