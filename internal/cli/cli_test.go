package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/saaramrani/things-go/internal/writer"
)

type fakeOpener struct{ err error }

func (f *fakeOpener) Open(url string) error { return f.err }

func TestVersionCommand(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(out.String()), &result); err != nil {
		t.Fatalf("invalid JSON: %v\nOutput: %s", err, out.String())
	}

	if result["version"] == "" {
		t.Error("version should not be empty")
	}
	if result["version"] != version {
		t.Errorf("version = %s, want %s", result["version"], version)
	}
}

func TestConfigShowNoFile(t *testing.T) {
	origPath := configPath
	configPath = filepath.Join(t.TempDir(), "nonexistent.yaml")
	defer func() { configPath = origPath }()

	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"config", "show"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(out.String()), &result); err != nil {
		t.Fatalf("output should be valid JSON: %v\nGot: %s", err, out.String())
	}
}

func TestAppErrorClassification(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code int
	}{
		{"things error", ErrThings("applescript failed"), 2},
		{"config error", ErrConfig("missing token"), 3},
		{"generic error", fmt.Errorf("something broke"), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyError(tt.err)
			if got != tt.code {
				t.Errorf("classifyError() = %d, want %d", got, tt.code)
			}
		})
	}
}

func TestListCommandRequiresTarget(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"list"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("list without target should error")
	}
}

func TestListCommandRejectsInvalidTarget(t *testing.T) {
	// Need a reader for PersistentPreRun
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"list", "nonexistent"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("list with invalid target should error")
	}
	if !strings.Contains(err.Error(), "invalid target") {
		t.Errorf("error should mention invalid target, got: %v", err)
	}
}

func TestGetCommandRequiresID(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"get"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("get without id should error")
	}
}

func TestSearchCommandRequiresQuery(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"search"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("search without query should error")
	}
}

func TestAddCommandRequiresTitle(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"add"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("add without --title should error")
	}
}

func TestAddProjectCommandRequiresTitle(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"add-project"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("add-project without --title should error")
	}
}

func TestUpdateCommandRequiresID(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"update"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("update without id should error")
	}
}

func TestUpdateRequiresAuthToken(t *testing.T) {
	origPath := configPath
	configPath = filepath.Join(t.TempDir(), "empty.yaml")
	defer func() { configPath = origPath }()

	thingsWriter = writer.NewWriter(&fakeOpener{})

	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"update", "SOME-ID", "--title", "test"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("update without auth-token should error")
	}
	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Code != 3 {
		t.Errorf("exit code = %d, want 3", appErr.Code)
	}
}

func TestUpdateProjectCommandRequiresID(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"update-project"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("update-project without id should error")
	}
}

func TestShowCommandRequiresTarget(t *testing.T) {
	out := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{"show"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("show without target should error")
	}
}
