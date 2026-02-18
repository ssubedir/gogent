package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"gogent/internal/llm"
	"gogent/internal/tools"
)

type OutputWriter interface {
	Write(format string, args ...any)
	WriteToolCall(name string, args map[string]any)
	WriteToolResult(name string, result string, err error)
	WriteThought(content string)
	WriteReasoning(content string)
	WriteFinal(content string)
	WriteAgentStart(name, task string)
}

type ConsoleOutput struct {
	w io.Writer
}

func NewConsoleOutput() *ConsoleOutput {
	return &ConsoleOutput{w: os.Stdout}
}

func (o *ConsoleOutput) Write(format string, args ...any) {
	fmt.Fprintf(o.w, format, args...)
}

func (o *ConsoleOutput) WriteToolCall(name string, args map[string]any) {
	argsJSON, _ := json.MarshalIndent(args, "", "  ")
	fmt.Fprintf(o.w, "\n┌─────────────────────────────────────────\n")
	fmt.Fprintf(o.w, "│ 🔧 TOOL CALL: %s\n", name)
	fmt.Fprintf(o.w, "├─────────────────────────────────────────\n")
	fmt.Fprintf(o.w, "│ Arguments:\n%s\n", string(argsJSON))
	fmt.Fprintf(o.w, "└─────────────────────────────────────────\n\n")
}

func (o *ConsoleOutput) WriteToolResult(name string, result string, err error) {
	if err != nil {
		fmt.Fprintf(o.w, "❌ ERROR [%s]: %s\n\n", name, err.Error())
		return
	}

	truncated := result
	if len(truncated) > 500 {
		truncated = truncated[:500] + "... (truncated)"
	}

	fmt.Fprintf(o.w, "✅ RESULT [%s]:\n%s\n\n", name, truncated)
}

func (o *ConsoleOutput) WriteThought(content string) {
	fmt.Fprintf(o.w, "\n💭 THOUGHT: %s\n", content)
}

func (o *ConsoleOutput) WriteReasoning(content string) {
	truncated := content
	if len(truncated) > 500 {
		truncated = truncated[:500] + "..."
	}
	fmt.Fprintf(o.w, "\n🧠 REASONING:\n%s\n", truncated)
}

func (o *ConsoleOutput) WriteFinal(content string) {
	fmt.Fprintf(o.w, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Fprintf(o.w, "📝 FINAL ANSWER:\n")
	fmt.Fprintf(o.w, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Fprintf(o.w, "%s\n", content)
}

func (o *ConsoleOutput) WriteAgentStart(name, task string) {
	fmt.Fprintf(o.w, "\n🚀 Starting agent: %s\n", name)
	fmt.Fprintf(o.w, "📋 Task: %s\n", task)
	fmt.Fprintf(o.w, "───────────────────────────────────────────\n")
}

const ReActSystemPrompt = `You are a helpful AI assistant that uses the ReAct (Reasoning and Acting) paradigm to solve problems.

You operate in a loop of Thought, Action, and Observation:

1. **Thought**: Think about what you need to do next
2. **Action**: Use a tool to gather information or perform a task
3. **Observation**: Review the result of your action

When you have a final answer, respond with it directly without using any tools.

Available tools:
%s

Guidelines:
- Always think before acting
- Use tools to gather information when needed
- Synthesize observations into coherent responses
- If a tool fails, try a different approach
- Provide clear, helpful final answers`

type ReActAgent struct {
	name         string
	provider     llm.Provider
	registry     *tools.Registry
	systemPrompt string
	toolCalls    []ToolCallRecord
	output       OutputWriter
	mu           sync.Mutex
	history      []Message
}

func NewReActAgent(name string, provider llm.Provider, registry *tools.Registry) *ReActAgent {
	return &ReActAgent{
		name:         name,
		provider:     provider,
		registry:     registry,
		systemPrompt: ReActSystemPrompt,
		output:       NewConsoleOutput(),
		history:      []Message{},
	}
}

func (a *ReActAgent) WithSystemPrompt(prompt string) *ReActAgent {
	a.systemPrompt = prompt
	return a
}

func (a *ReActAgent) WithOutput(w OutputWriter) *ReActAgent {
	a.output = w
	return a
}

func (a *ReActAgent) Name() string {
	return a.name
}

func (a *ReActAgent) ClearHistory() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.history = []Message{}
}

func (a *ReActAgent) Run(ctx context.Context, task string) (*Result, error) {
	state := &State{
		Task:     task,
		Messages: []Message{},
	}

	toolDefs := a.buildToolDefinitions()
	systemMsg := fmt.Sprintf(a.systemPrompt, toolDefs)

	state.Messages = append(state.Messages, Message{
		Role:    "system",
		Content: systemMsg,
	})

	a.mu.Lock()
	for _, msg := range a.history {
		state.Messages = append(state.Messages, msg)
	}
	a.mu.Unlock()

	state.Messages = append(state.Messages, Message{
		Role:    "user",
		Content: task,
	})

	a.toolCalls = []ToolCallRecord{}

	a.output.WriteAgentStart(a.name, task)

	for {
		state.Iterations++

		resp, err := a.callLLM(ctx, state.Messages)
		if err != nil {
			return nil, fmt.Errorf("LLM call failed: %w", err)
		}

		if resp.ReasoningContent != "" {
			a.output.WriteReasoning(resp.ReasoningContent)
		}

		if resp.Content != "" {
			a.output.WriteThought(resp.Content)
		}

		if len(resp.ToolCalls) == 0 {
			a.output.WriteFinal(resp.Content)

			a.mu.Lock()
			a.history = append(a.history, Message{Role: "user", Content: task})
			a.history = append(a.history, Message{Role: "assistant", Content: resp.Content})
			if len(a.history) > 50 {
				a.history = a.history[len(a.history)-50:]
			}
			a.mu.Unlock()

			return &Result{
				Output:     resp.Content,
				Iterations: state.Iterations,
				ToolCalls:  a.toolCalls,
			}, nil
		}

		state.Messages = append(state.Messages, Message{
			Role:    "assistant",
			Content: resp.Content,
		})

		for _, tc := range resp.ToolCalls {
			a.output.WriteToolCall(tc.Name, tc.Arguments)

			result, err := a.executeTool(ctx, tc.Name, tc.Arguments)

			record := ToolCallRecord{
				Name:      tc.Name,
				Arguments: tc.Arguments,
			}

			if err != nil {
				record.Error = err.Error()
				result = fmt.Sprintf("Error: %s", err.Error())
			} else {
				record.Result = result
			}

			a.output.WriteToolResult(tc.Name, result, err)

			a.mu.Lock()
			a.toolCalls = append(a.toolCalls, record)
			a.mu.Unlock()

			state.Messages = append(state.Messages, Message{
				Role:    "tool",
				Content: result,
			})
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
}

func (a *ReActAgent) callLLM(ctx context.Context, messages []Message) (*llm.Response, error) {
	llmMessages := make([]llm.Message, len(messages))
	for i, m := range messages {
		llmMessages[i] = llm.Message{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	req := llm.Request{
		Messages: llmMessages,
		Tools:    a.getToolDefinitions(),
	}

	return a.provider.Complete(ctx, req)
}

func (a *ReActAgent) executeTool(ctx context.Context, name string, args map[string]any) (string, error) {
	result, err := a.registry.Execute(ctx, name, args)
	if err != nil {
		return "", err
	}
	return result.Output, nil
}

func (a *ReActAgent) buildToolDefinitions() string {
	tools := a.registry.All()
	var lines []string
	for _, t := range tools {
		lines = append(lines, fmt.Sprintf("- %s: %s", t.Name, t.Description))
	}
	return strings.Join(lines, "\n")
}

func (a *ReActAgent) getToolDefinitions() []llm.ToolDefinition {
	tools := a.registry.All()
	defs := make([]llm.ToolDefinition, len(tools))
	for i, t := range tools {
		defs[i] = llm.ToolDefinition{
			Type: "function",
			Function: llm.ToolFunctionDefinition{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			},
		}
	}
	return defs
}
