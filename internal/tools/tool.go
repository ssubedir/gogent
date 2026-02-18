package tools

import (
	"context"
	"encoding/json"
)

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	Execute     ToolExecutor   `json:"-"`
	Source      string         `json:"source"`
}

type ToolExecutor func(ctx context.Context, args map[string]any) (string, error)

type ToolResult struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

func (t *Tool) ToDefinition() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"parameters":  t.Parameters,
		},
	}
}

func (t *Tool) ToJSON() string {
	b, _ := json.Marshal(t.ToDefinition())
	return string(b)
}
