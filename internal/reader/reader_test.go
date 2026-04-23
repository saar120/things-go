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

func TestReaderListHeadings(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"H1","name":"Phase 1","archived":false,"creationDate":"2026-04-06T10:00:00Z","modificationDate":null,"project":{"id":"p1","name":"Proj"}}]`,
	}
	r := NewReader(fake)

	headings, err := r.ListHeadings("PROJ-UUID")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(headings) != 1 {
		t.Fatalf("got %d headings, want 1", len(headings))
	}
	if headings[0].Name != "Phase 1" {
		t.Errorf("name = %s", headings[0].Name)
	}
	if headings[0].Project == nil || headings[0].Project.ID != "p1" {
		t.Errorf("project = %v", headings[0].Project)
	}
}

func TestReaderGetHeading(t *testing.T) {
	fake := &fakeExecutor{
		output: `{"id":"H1","name":"Phase 1","archived":false,"creationDate":"2026-04-06T10:00:00Z","modificationDate":null,"project":{"id":"p1","name":"Proj"}}`,
	}
	r := NewReader(fake)

	h, err := r.GetHeading("H1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.ID != "H1" {
		t.Errorf("ID = %s", h.ID)
	}
}

func TestReaderGetGeneric(t *testing.T) {
	fake := &fakeExecutor{
		output: `{"id":"p1","name":"Proj","status":"open","notes":"","tagNames":"work, urgent","creationDate":"2026-04-06T10:00:00Z"}`,
	}
	r := NewReader(fake)

	item, err := r.Get("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tags, ok := item["tags"].([]string)
	if !ok {
		t.Fatalf("tags should be flattened to []string, got %T", item["tags"])
	}
	if len(tags) != 2 || tags[0] != "work" || tags[1] != "urgent" {
		t.Errorf("tags = %v", tags)
	}
	if _, exists := item["tagNames"]; exists {
		t.Error("tagNames should be removed after flattening")
	}
}

func TestReaderSearchOnlyTodos(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"1","name":"Found","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":null}]`,
	}
	r := NewReader(fake)

	res, err := r.Search(SearchOpts{Query: "Found"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Todos) != 1 {
		t.Errorf("got %d todos, want 1", len(res.Todos))
	}
	if len(res.Projects) != 0 || len(res.Headings) != 0 {
		t.Errorf("non-todo results should be empty")
	}
}

func TestReaderSearchRegex(t *testing.T) {
	fake := &fakeExecutor{
		output: `[{"id":"1","name":"Meeting with Alice","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":null},{"id":"2","name":"Buy groceries","status":"open","notes":"","tagNames":"","creationDate":"2026-04-06T10:00:00Z","modificationDate":null}]`,
	}
	r := NewReader(fake)

	res, err := r.Search(SearchOpts{Query: "re:^Meet"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Todos) != 1 || res.Todos[0].Name != "Meeting with Alice" {
		t.Errorf("regex filter wrong: %v", res.Todos)
	}
}

func TestReaderSearchInvalidRegex(t *testing.T) {
	fake := &fakeExecutor{output: `[]`}
	r := NewReader(fake)
	_, err := r.Search(SearchOpts{Query: "re:[invalid"})
	if err == nil {
		t.Error("expected error for invalid regex")
	}
}
