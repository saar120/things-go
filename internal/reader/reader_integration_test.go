//go:build integration

package reader

import (
	"testing"
)

// These tests require Things 3 to be running on macOS.
// Run with: go test -tags integration ./internal/reader/... -v

func TestIntegrationListInbox(t *testing.T) {
	r := NewDefaultReader()
	todos, err := r.ListTodos("inbox", ListOpts{})
	if err != nil {
		t.Fatalf("failed to list inbox: %v", err)
	}
	t.Logf("Got %d inbox items", len(todos))
	for _, todo := range todos {
		if todo.ID == "" {
			t.Error("todo has empty ID")
		}
		if todo.Name == "" {
			t.Error("todo has empty Name")
		}
	}
}

func TestIntegrationListToday(t *testing.T) {
	r := NewDefaultReader()
	todos, err := r.ListTodos("today", ListOpts{})
	if err != nil {
		t.Fatalf("failed to list today: %v", err)
	}
	t.Logf("Got %d today items", len(todos))
}

func TestIntegrationListAreas(t *testing.T) {
	r := NewDefaultReader()
	areas, err := r.ListAreas(ListOpts{})
	if err != nil {
		t.Fatalf("failed to list areas: %v", err)
	}
	t.Logf("Got %d areas", len(areas))
}

func TestIntegrationListProjects(t *testing.T) {
	r := NewDefaultReader()
	projects, err := r.ListProjects(ListOpts{})
	if err != nil {
		t.Fatalf("failed to list projects: %v", err)
	}
	t.Logf("Got %d projects", len(projects))
}

func TestIntegrationListTags(t *testing.T) {
	r := NewDefaultReader()
	tags, err := r.ListTags()
	if err != nil {
		t.Fatalf("failed to list tags: %v", err)
	}
	t.Logf("Got %d tags", len(tags))
	for _, tag := range tags {
		if tag.Name == "" {
			t.Error("tag has empty name")
		}
	}
}

func TestIntegrationSearch(t *testing.T) {
	r := NewDefaultReader()
	todos, err := r.SearchTodos("test")
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}
	t.Logf("Got %d search results for 'test'", len(todos))
}
