package model

import (
	"encoding/json"
	"testing"
)

func TestTodoJSONNullDates(t *testing.T) {
	todo := Todo{
		ID:               "abc123",
		Name:             "Buy milk",
		Status:           "open",
		Notes:            "",
		Tags:             []string{},
		CreationDate:     "2026-04-06T10:00:00Z",
		ModificationDate: "2026-04-06T10:00:00Z",
	}

	data, err := json.Marshal(todo)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	for _, field := range []string{"activationDate", "dueDate", "completionDate", "cancellationDate", "project", "area"} {
		val, exists := raw[field]
		if !exists {
			t.Errorf("field %s missing from JSON", field)
		} else if val != nil {
			t.Errorf("field %s should be null, got %v", field, val)
		}
	}
}

func TestTodoJSONWithDates(t *testing.T) {
	date := "2026-04-07"
	todo := Todo{
		ID:               "abc123",
		Name:             "Buy milk",
		Status:           "open",
		Tags:             []string{"errands", "grocery"},
		CreationDate:     "2026-04-06T10:00:00Z",
		ModificationDate: "2026-04-06T10:00:00Z",
		ActivationDate:   &date,
		DueDate:          &date,
	}

	data, err := json.Marshal(todo)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	if raw["activationDate"] != "2026-04-07" {
		t.Errorf("activationDate = %v, want 2026-04-07", raw["activationDate"])
	}

	tags, ok := raw["tags"].([]interface{})
	if !ok || len(tags) != 2 {
		t.Errorf("tags = %v, want [errands, grocery]", raw["tags"])
	}
}

func TestTodoFromAppleScriptJSON(t *testing.T) {
	input := `{
		"id": "ABC123",
		"name": "Test task",
		"status": "open",
		"notes": "",
		"tagNames": "tag1, tag2",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": "2026-04-06T10:00:00Z"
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
}

func TestTodoFromAppleScriptJSONEmptyTags(t *testing.T) {
	input := `{
		"id": "ABC123",
		"name": "Test task",
		"status": "open",
		"notes": "",
		"tagNames": "",
		"creationDate": "2026-04-06T10:00:00Z",
		"modificationDate": "2026-04-06T10:00:00Z"
	}`

	todo, err := TodoFromAppleScriptJSON([]byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(todo.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", todo.Tags)
	}
}

func TestProjectJSONOmitsEmptyTodos(t *testing.T) {
	proj := Project{
		ID:               "proj1",
		Name:             "My Project",
		Status:           "open",
		Tags:             []string{},
		CreationDate:     "2026-04-06T10:00:00Z",
		ModificationDate: "2026-04-06T10:00:00Z",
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
