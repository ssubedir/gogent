package tools

import (
	"context"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r == nil {
		t.Fatal("expected non-nil registry")
	}

	if r.tools == nil {
		t.Error("expected tools map to be initialized")
	}
}

func TestRegistryRegister(t *testing.T) {
	r := NewRegistry()

	tool := &Tool{
		Name:        "test_tool",
		Description: "Test tool",
		Execute:     func(ctx context.Context, args map[string]any) (string, error) { return "ok", nil },
	}

	err := r.Register(tool)
	if err != nil {
		t.Errorf("unexpected error on first register: %v", err)
	}

	err = r.Register(tool)
	if err == nil {
		t.Error("expected error on duplicate register")
	}
}

func TestRegistryMustRegister(t *testing.T) {
	r := NewRegistry()

	tool := &Tool{Name: "must_tool"}
	r.MustRegister(tool)

	found, ok := r.Get("must_tool")
	if !ok {
		t.Error("expected tool to be registered")
	}
	if found.Name != "must_tool" {
		t.Errorf("expected name 'must_tool', got %s", found.Name)
	}

	tool2 := &Tool{Name: "must_tool"}
	r.MustRegister(tool2)
}

func TestRegistryGet(t *testing.T) {
	r := NewRegistry()
	tool := &Tool{Name: "get_tool"}
	r.Register(tool)

	found, ok := r.Get("get_tool")
	if !ok {
		t.Error("expected to find tool")
	}
	if found.Name != "get_tool" {
		t.Errorf("expected name 'get_tool', got %s", found.Name)
	}

	_, ok = r.Get("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent tool")
	}
}

func TestRegistryAll(t *testing.T) {
	r := NewRegistry()

	tools := r.All()
	if len(tools) != 0 {
		t.Errorf("expected empty registry, got %d tools", len(tools))
	}

	r.Register(&Tool{Name: "tool1", Source: "s1"})
	r.Register(&Tool{Name: "tool2", Source: "s2"})

	tools = r.All()
	if len(tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(tools))
	}
}

func TestRegistryNames(t *testing.T) {
	r := NewRegistry()
	r.Register(&Tool{Name: "alpha"})
	r.Register(&Tool{Name: "beta"})

	names := r.Names()
	if len(names) != 2 {
		t.Errorf("expected 2 names, got %d", len(names))
	}
}

func TestRegistryNamesWithSource(t *testing.T) {
	r := NewRegistry()
	r.Register(&Tool{Name: "tool1", Source: "builtin"})
	r.Register(&Tool{Name: "tool2", Source: "mcp"})

	names := r.NamesWithSource()
	if len(names) != 2 {
		t.Errorf("expected 2 names, got %d", len(names))
	}
}

func TestRegistryExecute(t *testing.T) {
	r := NewRegistry()
	r.Register(&Tool{
		Name: "exec_tool",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			return "result", nil
		},
	})

	result, err := r.Execute(context.Background(), "exec_tool", map[string]any{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Output != "result" {
		t.Errorf("expected output 'result', got %s", result.Output)
	}

	_, err = r.Execute(context.Background(), "nonexistent", map[string]any{})
	if err == nil {
		t.Error("expected error for nonexistent tool")
	}
}

func TestRegistryMerge(t *testing.T) {
	r1 := NewRegistry()
	r1.Register(&Tool{Name: "tool1"})

	r2 := NewRegistry()
	r2.Register(&Tool{Name: "tool2"})

	err := r1.Merge(r2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(r1.Names()) != 2 {
		t.Errorf("expected 2 tools after merge, got %d", len(r1.Names()))
	}

	r3 := NewRegistry()
	r3.Register(&Tool{Name: "tool1"})

	err = r1.Merge(r3)
	if err == nil {
		t.Error("expected error on duplicate tool merge")
	}
}
