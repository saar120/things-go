package reader

import (
	"encoding/json"
	"os/exec"

	"github.com/saaramrani/things-go/internal/model"
)

// Executor runs an AppleScript and returns stdout.
type Executor interface {
	Run(script string) (string, error)
}

// OSAExecutor runs AppleScript via osascript.
type OSAExecutor struct{}

func (o *OSAExecutor) Run(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Reader reads Things 3 data via AppleScript.
type Reader struct {
	exec Executor
}

func NewReader(exec Executor) *Reader {
	return &Reader{exec: exec}
}

func NewDefaultReader() *Reader {
	return &Reader{exec: &OSAExecutor{}}
}

func (r *Reader) ListTodos(target string, opts ListOpts) ([]model.Todo, error) {
	script := ListScript(target, opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.TodosFromAppleScriptJSON([]byte(output))
}

func (r *Reader) ListAreas(opts ListOpts) ([]model.Area, error) {
	script := ListScript("areas", opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var areas []model.Area
	if err := json.Unmarshal([]byte(output), &areas); err != nil {
		return nil, err
	}
	return areas, nil
}

func (r *Reader) ListProjects(opts ListOpts) ([]model.Project, error) {
	script := ListScript("projects", opts)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var projects []model.Project
	if err := json.Unmarshal([]byte(output), &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *Reader) ListTags() ([]model.Tag, error) {
	script := ListScript("tags", ListOpts{})
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	var tags []model.Tag
	if err := json.Unmarshal([]byte(output), &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *Reader) GetTodo(id string) (model.Todo, error) {
	script := GetScript(id)
	output, err := r.exec.Run(script)
	if err != nil {
		return model.Todo{}, err
	}
	return model.TodoFromAppleScriptJSON([]byte(output))
}

func (r *Reader) SearchTodos(query string) ([]model.Todo, error) {
	script := SearchScript(query)
	output, err := r.exec.Run(script)
	if err != nil {
		return nil, err
	}
	return model.TodosFromAppleScriptJSON([]byte(output))
}
