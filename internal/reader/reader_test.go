package reader

import (
	"fmt"
	"testing"
)

type fakeExecutor struct {
	output string
	err    error
}

func (f *fakeExecutor) Run(script string) (string, error) {
	return f.output, f.err
}

func TestReaderListTodos(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"1","name":"Task 1","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":"2026-04-06T10:00:00Z"}]`,
	}
	r := NewReader(fake)

	todos, err := r.ListTodos("today", ListOpts{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(todos) != 1 {
		t.Fatalf("got %d todos, want 1", len(todos))
	}
	if todos[0].Name != "Task 1" {
		t.Errorf("name = %s, want Task 1", todos[0].Name)
	}
	if len(todos[0].Tags) != 0 {
		t.Errorf("tags = %v, want empty", todos[0].Tags)
	}
}

func TestReaderListTodosWithTags(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"1","name":"Task 1","status":"open","notes":"","tagNames":"work, urgent","creationDate":"2026-04-06T10:00:00Z","modificationDate":"2026-04-06T10:00:00Z"}]`,
	}
	r := NewReader(fake)

	todos, err := r.ListTodos("today", ListOpts{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(todos[0].Tags) != 2 || todos[0].Tags[0] != "work" {
		t.Errorf("tags = %v, want [work, urgent]", todos[0].Tags)
	}
}

func TestReaderGetTodo(t *testing.T) {
	fake := &fakeExecutor{
		output: `{"id":"ABC","name":"Found it","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":null,"project":{"id":"p1","name":"Proj"},"area":null}`,
	}
	r := NewReader(fake)

	todo, err := r.GetTodo("ABC")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todo.Name != "Found it" {
		t.Errorf("name = %s, want Found it", todo.Name)
	}
	if todo.Project == nil || todo.Project.Name != "Proj" {
		t.Errorf("project = %v, want {p1, Proj}", todo.Project)
	}
	if todo.Area != nil {
		t.Errorf("area should be nil, got %v", todo.Area)
	}
}

func TestReaderAppleScriptError(t *testing.T) {
	fake := &fakeExecutor{
		err: fmt.Errorf("execution error: Things3 is not running"),
	}
	r := NewReader(fake)

	_, err := r.ListTodos("today", ListOpts{})
	if err == nil {
		t.Error("expected error for AppleScript failure")
	}
}

func TestReaderListAreas(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"area1","name":"Work"},{"id":"area2","name":"Personal"}]`,
	}
	r := NewReader(fake)

	areas, err := r.ListAreas(ListOpts{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(areas) != 2 {
		t.Fatalf("got %d areas, want 2", len(areas))
	}
	if areas[0].Name != "Work" {
		t.Errorf("name = %s, want Work", areas[0].Name)
	}
}

func TestReaderListTags(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"name":"urgent"},{"name":"errands"}]`,
	}
	r := NewReader(fake)

	tags, err := r.ListTags()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) != 2 || tags[0].Name != "urgent" {
		t.Errorf("tags = %v", tags)
	}
}

func TestReaderSearchTodos(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"1","name":"Buy milk","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":"2026-04-06T10:00:00Z"}]`,
	}
	r := NewReader(fake)

	todos, err := r.SearchTodos("milk")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(todos) != 1 || todos[0].Name != "Buy milk" {
		t.Errorf("search result = %v", todos)
	}
}

func TestReaderListEmptyResult(t *testing.T) {
	fake := &fakeExecutor{output: `[]`}
	r := NewReader(fake)

	todos, err := r.ListTodos("inbox", ListOpts{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("got %d todos, want 0", len(todos))
	}
}
