package model

import (
	"encoding/json"
	"strings"
)

// Ref is a reference to a project or area (as returned by Things 3 JSON).
type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Todo struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	Notes            string   `json:"notes"`
	Tags             []string `json:"tags"`
	CreationDate     string   `json:"creationDate"`
	ModificationDate *string  `json:"modificationDate"`
	When             *string  `json:"when"`
	DueDate          *string  `json:"dueDate"`
	CompletionDate   *string  `json:"completionDate"`
	CancellationDate *string  `json:"cancellationDate"`
	Project          *Ref     `json:"project"`
	Area             *Ref     `json:"area"`
}

type Project struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	Notes            string   `json:"notes"`
	Tags             []string `json:"tags"`
	CreationDate     string   `json:"creationDate"`
	ModificationDate *string  `json:"modificationDate"`
	When             *string  `json:"when"`
	DueDate          *string  `json:"dueDate"`
	CompletionDate   *string  `json:"completionDate"`
	CancellationDate *string  `json:"cancellationDate"`
	Area             *Ref     `json:"area"`
	Todos            []Todo   `json:"todos,omitempty"`
}

type Area struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Projects []Project `json:"projects,omitempty"`
	Todos    []Todo    `json:"todos,omitempty"`
}

type Tag struct {
	Name string `json:"name"`
}

// appleScriptTodo mirrors the JSON from _private_experimental_ json.
// project/area come as objects {"id":"...","name":"..."} or null.
type appleScriptTodo struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Status           string           `json:"status"`
	Notes            string           `json:"notes"`
	TagNames         string           `json:"tagNames"`
	CreationDate     string           `json:"creationDate"`
	ModificationDate *string          `json:"modificationDate"`
	When             *string          `json:"when"`
	DueDate          *string          `json:"dueDate"`
	CompletionDate   *string          `json:"completionDate"`
	CancellationDate *string          `json:"cancellationDate"`
	Project          json.RawMessage  `json:"project"`
	Area             json.RawMessage  `json:"area"`
}

func splitTags(tagNames string) []string {
	if tagNames == "" {
		return []string{}
	}
	parts := strings.Split(tagNames, ",")
	tags := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	return tags
}

func parseRef(raw json.RawMessage) *Ref {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var ref Ref
	if err := json.Unmarshal(raw, &ref); err != nil {
		// If it's not an object, try as a plain string (future-proofing)
		var s string
		if err2 := json.Unmarshal(raw, &s); err2 == nil {
			return &Ref{Name: s}
		}
		return nil
	}
	return &ref
}

func todoFromRaw(raw appleScriptTodo) Todo {
	return Todo{
		ID:               raw.ID,
		Name:             raw.Name,
		Status:           raw.Status,
		Notes:            raw.Notes,
		Tags:             splitTags(raw.TagNames),
		CreationDate:     raw.CreationDate,
		ModificationDate: raw.ModificationDate,
		When:             raw.When,
		DueDate:          raw.DueDate,
		CompletionDate:   raw.CompletionDate,
		CancellationDate: raw.CancellationDate,
		Project:          parseRef(raw.Project),
		Area:             parseRef(raw.Area),
	}
}

func TodoFromAppleScriptJSON(data []byte) (Todo, error) {
	var raw appleScriptTodo
	if err := json.Unmarshal(data, &raw); err != nil {
		return Todo{}, err
	}
	return todoFromRaw(raw), nil
}

func TodosFromAppleScriptJSON(data []byte) ([]Todo, error) {
	var raws []appleScriptTodo
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, err
	}
	todos := make([]Todo, len(raws))
	for i, raw := range raws {
		todos[i] = todoFromRaw(raw)
	}
	return todos, nil
}
