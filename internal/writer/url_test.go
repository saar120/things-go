package writer

import (
	"net/url"
	"strings"
	"testing"
)

func TestBuildAddURL(t *testing.T) {
	opts := AddOpts{
		Title:    "Buy milk",
		When:     "tomorrow",
		Tags:     "errands,grocery",
		Notes:    "Oat milk preferred",
		Deadline: "2026-04-10",
	}

	u := BuildAddURL(opts)

	if !strings.HasPrefix(u, "things:///add?") {
		t.Fatalf("wrong prefix: %s", u)
	}

	parsed, _ := url.Parse(u)
	q := parsed.Query()

	if q.Get("title") != "Buy milk" {
		t.Errorf("title = %s", q.Get("title"))
	}
	if q.Get("when") != "tomorrow" {
		t.Errorf("when = %s", q.Get("when"))
	}
	if q.Get("tags") != "errands,grocery" {
		t.Errorf("tags = %s", q.Get("tags"))
	}
	if q.Get("notes") != "Oat milk preferred" {
		t.Errorf("notes = %s", q.Get("notes"))
	}
	if q.Get("deadline") != "2026-04-10" {
		t.Errorf("deadline = %s", q.Get("deadline"))
	}
}

func TestBuildAddURLMinimal(t *testing.T) {
	opts := AddOpts{Title: "Simple task"}
	u := BuildAddURL(opts)

	parsed, _ := url.Parse(u)
	q := parsed.Query()

	if q.Get("title") != "Simple task" {
		t.Errorf("title = %s", q.Get("title"))
	}
	if q.Get("when") != "" {
		t.Error("when should be absent")
	}
	if q.Get("tags") != "" {
		t.Error("tags should be absent")
	}
}

func TestBuildAddURLWithChecklist(t *testing.T) {
	opts := AddOpts{
		Title:     "Pack bag",
		Checklist: "laptop,charger,notebook",
	}
	u := BuildAddURL(opts)
	parsed, _ := url.Parse(u)
	q := parsed.Query()

	items := q.Get("checklist-items")
	if !strings.Contains(items, "\n") {
		t.Errorf("checklist-items should be newline-separated, got: %s", items)
	}
}

func TestBuildAddProjectURL(t *testing.T) {
	opts := AddProjectOpts{
		Title: "New Project",
		Area:  "Work",
		Tags:  "important",
		Todos: "Task 1,Task 2",
	}

	u := BuildAddProjectURL(opts)

	if !strings.HasPrefix(u, "things:///add-project?") {
		t.Fatalf("wrong prefix: %s", u)
	}

	parsed, _ := url.Parse(u)
	q := parsed.Query()

	if q.Get("title") != "New Project" {
		t.Errorf("title = %s", q.Get("title"))
	}
	if q.Get("area") != "Work" {
		t.Errorf("area = %s", q.Get("area"))
	}
	todos := q.Get("to-dos")
	if !strings.Contains(todos, "\n") {
		t.Errorf("to-dos should be newline-separated, got: %s", todos)
	}
}

func TestBuildUpdateURL(t *testing.T) {
	opts := UpdateOpts{
		ID:        "UUID-123",
		AuthToken: "secret-token",
		Title:     "Updated title",
		AddTags:   "new-tag",
	}

	u := BuildUpdateURL(opts)

	if !strings.HasPrefix(u, "things:///update?") {
		t.Fatalf("wrong prefix: %s", u)
	}

	parsed, _ := url.Parse(u)
	q := parsed.Query()

	if q.Get("id") != "UUID-123" {
		t.Errorf("id = %s", q.Get("id"))
	}
	if q.Get("auth-token") != "secret-token" {
		t.Errorf("auth-token = %s", q.Get("auth-token"))
	}
	if q.Get("title") != "Updated title" {
		t.Errorf("title = %s", q.Get("title"))
	}
	if q.Get("add-tags") != "new-tag" {
		t.Errorf("add-tags = %s", q.Get("add-tags"))
	}
}

func TestBuildUpdateProjectURL(t *testing.T) {
	opts := UpdateProjectOpts{
		ID:          "PROJ-456",
		AuthToken:   "secret-token",
		AppendNotes: "More details",
	}

	u := BuildUpdateProjectURL(opts)

	if !strings.HasPrefix(u, "things:///update-project?") {
		t.Fatalf("wrong prefix: %s", u)
	}

	parsed, _ := url.Parse(u)
	q := parsed.Query()

	if q.Get("append-notes") != "More details" {
		t.Errorf("append-notes = %s", q.Get("append-notes"))
	}
}

func TestBuildShowURL(t *testing.T) {
	u := BuildShowURL("inbox")
	if u != "things:///show?id=inbox" {
		t.Errorf("show url = %s", u)
	}

	u2 := BuildShowURL("UUID-789")
	if u2 != "things:///show?id=UUID-789" {
		t.Errorf("show url = %s", u2)
	}
}

func TestBuildAddURLSpecialChars(t *testing.T) {
	opts := AddOpts{Title: "Task with spaces & symbols!"}
	u := BuildAddURL(opts)

	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatalf("invalid URL: %v", err)
	}
	if parsed.Query().Get("title") != "Task with spaces & symbols!" {
		t.Errorf("title not properly encoded/decoded")
	}
}

func TestBuildAddURLUsesPercentEncoding(t *testing.T) {
	opts := AddOpts{Title: "Buy milk"}
	u := BuildAddURL(opts)

	// Things URL scheme needs %20, not + for spaces
	if strings.Contains(u, "Buy+milk") {
		t.Errorf("URL should use %%20 not + for spaces: %s", u)
	}
	if !strings.Contains(u, "Buy%20milk") {
		t.Errorf("URL should contain Buy%%20milk: %s", u)
	}
}
