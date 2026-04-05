package writer

import (
	"strings"
	"testing"
)

type fakeOpener struct {
	lastURL string
	err     error
}

func (f *fakeOpener) Open(url string) error {
	f.lastURL = url
	return f.err
}

func TestWriterAdd(t *testing.T) {
	fake := &fakeOpener{}
	w := NewWriter(fake)

	err := w.Add(AddOpts{Title: "Test task", When: "today"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(fake.lastURL, "things:///add") {
		t.Errorf("URL should start with things:///add, got: %s", fake.lastURL)
	}
	if !strings.Contains(fake.lastURL, "title=Test") {
		t.Errorf("URL should contain title, got: %s", fake.lastURL)
	}
}

func TestWriterAddProject(t *testing.T) {
	fake := &fakeOpener{}
	w := NewWriter(fake)

	err := w.AddProject(AddProjectOpts{Title: "Test project", Area: "Work"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(fake.lastURL, "things:///add-project") {
		t.Errorf("URL should start with things:///add-project, got: %s", fake.lastURL)
	}
}

func TestWriterUpdate(t *testing.T) {
	fake := &fakeOpener{}
	w := NewWriter(fake)

	err := w.Update(UpdateOpts{ID: "123", AuthToken: "tok", Title: "Updated"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(fake.lastURL, "things:///update") {
		t.Errorf("URL should contain things:///update, got: %s", fake.lastURL)
	}
	if !strings.Contains(fake.lastURL, "auth-token=tok") {
		t.Errorf("URL should contain auth-token, got: %s", fake.lastURL)
	}
}

func TestWriterShow(t *testing.T) {
	fake := &fakeOpener{}
	w := NewWriter(fake)

	err := w.Show("inbox")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(fake.lastURL, "things:///show") {
		t.Errorf("URL should contain things:///show, got: %s", fake.lastURL)
	}
}

func TestWriterOpenerError(t *testing.T) {
	fake := &fakeOpener{err: &testError{"open failed"}}
	w := NewWriter(fake)
	err := w.Add(AddOpts{Title: "test"})
	if err == nil {
		t.Error("expected error when opener fails")
	}
}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }
