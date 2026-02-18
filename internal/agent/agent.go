package agent

import (
	"context"
)

type Agent interface {
	Run(ctx context.Context, task string) (*Result, error)
	Name() string
}

type Result struct {
	Output     string
	Iterations int
	ToolCalls  []ToolCallRecord
}

type ToolCallRecord struct {
	Name      string
	Arguments map[string]any
	Result    string
	Error     string
}

type State struct {
	Task       string
	Messages   []Message
	Iterations int
	Done       bool
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
