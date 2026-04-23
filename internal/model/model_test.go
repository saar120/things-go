package model

import (
	"encoding/json"
	"testing"
)

func TestTodoJSONNullFields(t *testing.T) {
	todo := Todo{
		ID:           "abc123",
		Name:         "Buy milk",
		Status:       "open",
		Notes:        "",
		Tags:         []string{},
		CreationDate: "2026-04-06T10:00:00Z",
	}

	data, err := json.Marshal(todo)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	for _, field := range []string{"when", "dueDate", "completionDate", "cancellationDate", "project", "area", "modificationDate"} {
		val, exists := raw[field]
		if !exists {
			t.Errorf("field %s missing from JSON", field)
		} else if val != nil {
			t.Errorf("field %s should be null, got %v", field, val)
		}
	}
}

func TestTodoJSONWithDates(t *testing.T) {
	when := "2026-04-07T09:00:00Z"
	dueDate := "2026-04-10"
	todo := Todo{
		ID:           "abc123",
		Name:         "Buy milk",
		Status:       "open",
		Tags:         []string{"errands", "grocery"},
		CreationDate: "2026-04-06T10:00:00Z",
		When:         &when,
		DueDate:      &dueDate,
	}

	data, err := json.Marshal(todo)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	if raw["when"] != when {
		t.Errorf("when = %v, want %s", raw["when"], when)
	}

	tags, ok := raw["tags"].([]interface{})
	if !ok || len(tags) != 2 {
		t.Errorf("tags = %v, want [errands, grocery]", raw["tags"])
	}
}

func TestTodoJSONWithProjectRef(t *testing.T) {
	todo := Todo{
		ID:           "abc123",
		Name:         "Task in project",
		Status:       "open",
		Tags:         []string{},
		CreationDate: "2026-04-06T10:00:00Z",
		Project:      &Ref{ID: "proj1", Name: "My Project"},
	}

	data, err := json.Marshal(todo)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	proj, ok := raw["project"].(map[string]interface{})
	if !ok {
		t.Fatalf("project should be an object, got %T", raw["project"])
	}
	if proj["name"] != "My Project" {
		t.Errorf("project.name = %v, want My Project", proj["name"])
	}
}

func TestTodoFromAppleScriptJSON(t *testing.T) {
	// Simulates actual _private_experimental_ json output
	input := `{
		"id": "ABC123",
		"name": "Test task",
		"status": "open",
		"notes": "",
		"tagNames": "tag1, tag2",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null,
		"when": "2026-04-07T09:00:00Z",
		"project": {"id": "proj1", "name": "My Project"}
	}`

	todo, err := TodoFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if todo.ID != "ABC123" {
		t.Errorf("ID = %s, want ABC123", todo.ID)
	}
	if len(todo.Tags) != 2 || todo.Tags[0] != "tag1" || todo.Tags[1] != "tag2" {
		t.Errorf("Tags = %v, want [tag1, tag2]", todo.Tags)
	}
	if todo.Project == nil || todo.Project.Name != "My Project" {
		t.Errorf("Project = %v, want {proj1, My Project}", todo.Project)
	}
	if todo.When == nil || *todo.When != "2026-04-07T09:00:00Z" {
		t.Errorf("When = %v, want 2026-04-07T09:00:00Z", todo.When)
	}
}

func TestTodoFromAppleScriptJSONNullProject(t *testing.T) {
	input := `{
		"id": "ABC123",
		"name": "Test task",
		"status": "open",
		"notes": "",
		"tagNames": "",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null,
		"project": null,
		"area": null
	}`

	todo, err := TodoFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if todo.Project != nil {
		t.Errorf("Project should be nil, got %v", todo.Project)
	}
	if todo.Area != nil {
		t.Errorf("Area should be nil, got %v", todo.Area)
	}
}

func TestTodoFromAppleScriptJSONEmptyTags(t *testing.T) {
	input := `{
		"id": "ABC123",
		"name": "Test task",
		"status": "open",
		"notes": "",
		"tagNames": "",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null
	}`

	todo, err := TodoFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(todo.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", todo.Tags)
	}
}

func TestTodoFromAppleScriptJSONWithHeading(t *testing.T) {
	input := `{
		"id": "T1",
		"name": "Under a heading",
		"status": "open",
		"notes": "",
		"tagNames": "",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null,
		"project": {"id": "p1", "name": "Proj"},
		"heading": {"id": "h1", "name": "Phase 1"}
	}`

	todo, err := TodoFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if todo.Heading == nil || todo.Heading.ID != "h1" || todo.Heading.Name != "Phase 1" {
		t.Errorf("Heading = %v, want {h1, Phase 1}", todo.Heading)
	}
}

func TestHeadingFromAppleScriptJSON(t *testing.T) {
	input := `{
		"id": "H1",
		"name": "Planning",
		"archived": false,
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null,
		"project": {"id": "p1", "name": "My Project"}
	}`
	h, err := HeadingFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if h.ID != "H1" || h.Name != "Planning" {
		t.Errorf("ID/Name = %s/%s", h.ID, h.Name)
	}
	if h.Archived {
		t.Errorf("Archived should be false")
	}
	if h.Project == nil || h.Project.Name != "My Project" {
		t.Errorf("Project = %v", h.Project)
	}
}

func TestHeadingsFromAppleScriptJSONEmpty(t *testing.T) {
	hs, err := HeadingsFromAppleScriptJSON([]byte(`[]`))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(hs) != 0 {
		t.Errorf("got %d headings, want 0", len(hs))
	}
}

func TestHeadingArchivedTrue(t *testing.T) {
	input := `{
		"id": "H2",
		"name": "Done",
		"archived": true,
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": null,
		"project": null
	}`
	h, err := HeadingFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if !h.Archived {
		t.Errorf("Archived should be true")
	}
	if h.Project != nil {
		t.Errorf("Project should be nil")
	}
}

func TestProjectJSONOmitsEmptyTodos(t *testing.T) {
	proj := Project{
		ID:           "proj1",
		Name:         "My Project",
		Status:       "open",
		Tags:         []string{},
		CreationDate: "2026-04-06T10:00:00Z",
	}

	data, err := json.Marshal(proj)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	if _, exists := raw["todos"]; exists {
		t.Error("todos should be omitted when empty")
	}
}
