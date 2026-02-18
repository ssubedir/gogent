package tools

import (
	"context"
	"testing"
)

func TestToolToDefinition(t *testing.T) {
	tool := &Tool{
		Name:        "test_tool",
		Description: "A test tool",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "The search query",
				},
			},
		},
		Source: "builtin",
	}

	def := tool.ToDefinition()

	if def["type"] != "function" {
		t.Errorf("expected type 'function', got %v", def["type"])
	}

	fn, ok := def["function"].(map[string]any)
	if !ok {
		t.Fatal("expected function to be a map")
	}

	if fn["name"] != "test_tool" {
		t.Errorf("expected name 'test_tool', got %v", fn["name"])
	}

	if fn["description"] != "A test tool" {
		t.Errorf("expected description 'A test tool', got %v", fn["description"])
	}
}

func TestToolToJSON(t *testing.T) {
	tool := &Tool{
		Name:        "json_tool",
		Description: "Tool for JSON test",
		Parameters:  map[string]any{},
		Source:      "test",
	}

	json := tool.ToJSON()

	if json == "" {
		t.Error("expected non-empty JSON string")
	}

	if !contains(json, `"name":"json_tool"`) {
		t.Errorf("expected JSON to contain tool name, got %s", json)
	}
}

func TestToolResult(t *testing.T) {
	tests := []struct {
		name   string
		result ToolResult
	}{
		{
			name:   "with output",
			result: ToolResult{Output: "success"},
		},
		{
			name:   "with error",
			result: ToolResult{Error: "failed"},
		},
		{
			name:   "with both",
			result: ToolResult{Output: "partial", Error: "warning"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.result.Output == "" && tt.result.Error == "" {
				t.Error("expected result to have either output or error")
			}
		})
	}
}

func TestToolExecutor(t *testing.T) {
	executed := false
	executor := func(ctx context.Context, args map[string]any) (string, error) {
		executed = true
		return "executed", nil
	}

	tool := &Tool{
		Name:    "exec_tool",
		Execute: executor,
	}

	result, err := tool.Execute(context.Background(), map[string]any{"arg": "value"})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if !executed {
		t.Error("expected executor to be called")
	}

	if result != "executed" {
		t.Errorf("expected result 'executed', got %s", result)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
