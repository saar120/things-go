package model

import (
	"encoding/json"
	"strings"
)

type Todo struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	Notes            string   `json:"notes"`
	Tags             []string `json:"tags"`
	CreationDate     string   `json:"creationDate"`
	ModificationDate string   `json:"modificationDate"`
	ActivationDate   *string  `json:"activationDate"`
	DueDate          *string  `json:"dueDate"`
	CompletionDate   *string  `json:"completionDate"`
	CancellationDate *string  `json:"cancellationDate"`
	Project          *string  `json:"project"`
	Area             *string  `json:"area"`
}

type Project struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	Notes            string   `json:"notes"`
	Tags             []string `json:"tags"`
	CreationDate     string   `json:"creationDate"`
	ModificationDate string   `json:"modificationDate"`
	ActivationDate   *string  `json:"activationDate"`
	DueDate          *string  `json:"dueDate"`
	CompletionDate   *string  `json:"completionDate"`
	CancellationDate *string  `json:"cancellationDate"`
	Area             *string  `json:"area"`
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

// appleScriptTodo mirrors the JSON from _private_experimental_ json
type appleScriptTodo struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Status           string  `json:"status"`
	Notes            string  `json:"notes"`
	TagNames         string  `json:"tagNames"`
	CreationDate     string  `json:"creationDate"`
	ModificationDate string  `json:"modificationDate"`
	ActivationDate   *string `json:"activationDate"`
	DueDate          *string `json:"dueDate"`
	CompletionDate   *string `json:"completionDate"`
	CancellationDate *string `json:"cancellationDate"`
	Project          *string `json:"project"`
	Area             *string `json:"area"`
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

func todoFromRaw(raw appleScriptTodo) Todo {
	return Todo{
		ID:               raw.ID,
		Name:             raw.Name,
		Status:           raw.Status,
		Notes:            raw.Notes,
		Tags:             splitTags(raw.TagNames),
		CreationDate:     raw.CreationDate,
		ModificationDate: raw.ModificationDate,
		ActivationDate:   raw.ActivationDate,
		DueDate:          raw.DueDate,
		CompletionDate:   raw.CompletionDate,
		CancellationDate: raw.CancellationDate,
		Project:          raw.Project,
		Area:             raw.Area,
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
