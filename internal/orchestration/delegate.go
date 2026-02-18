package orchestration

import (
	"context"
	"encoding/json"
	"fmt"

	"gogent/internal/agent"
	"gogent/internal/tools"
)

func NewDelegateTool(workers map[string]agent.Agent, sharedCtx *Context) *tools.Tool {
	return &tools.Tool{
		Name:        "delegate",
		Description: "Delegate a task to a specialized worker agent. Use this to assign work to workers who can handle specific types of tasks.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"agent": map[string]any{
					"type":        "string",
					"description": "The name of the worker agent to delegate to",
				},
				"task": map[string]any{
					"type":        "string",
					"description": "The specific task for the worker to complete",
				},
				"context": map[string]any{
					"type":        "object",
					"description": "Optional context data to pass to the worker",
				},
			},
			"required": []string{"agent", "task"},
		},
		Source: "orchestration",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			agentName, ok := args["agent"].(string)
			if !ok {
				return "", fmt.Errorf("agent must be a string")
			}

			task, ok := args["task"].(string)
			if !ok {
				return "", fmt.Errorf("task must be a string")
			}

			if contextData, ok := args["context"].(map[string]any); ok {
				for k, v := range contextData {
					sharedCtx.Set(k, v)
				}
			}

			worker, exists := workers[agentName]
			if !exists {
				available := make([]string, 0, len(workers))
				for name := range workers {
					available = append(available, name)
				}
				return "", fmt.Errorf("worker %q not found. Available workers: %v", agentName, available)
			}

			fmt.Printf("\n┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓\n")
			fmt.Printf("┃ 🤖 DELEGATING TO: %-20s ┃\n", agentName)
			fmt.Printf("┃ Task: %-33s ┃\n", truncate(task, 33))
			fmt.Printf("┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛\n")

			result, err := worker.Run(ctx, task)
			if err != nil {
				fmt.Printf("┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓\n")
				fmt.Printf("┃ ❌ WORKER FAILED: %-20s ┃\n", agentName)
				fmt.Printf("┃ Error: %-32s ┃\n", truncate(err.Error(), 32))
				fmt.Printf("┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛\n")
				return "", fmt.Errorf("worker %q failed: %w", agentName, err)
			}

			fmt.Printf("\n┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓\n")
			fmt.Printf("┃ ✅ WORKER COMPLETED: %-18s ┃\n", agentName)
			fmt.Printf("┃ Iterations: %-27d ┃\n", result.Iterations)
			fmt.Printf("┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛\n")

			response := map[string]any{
				"agent":      agentName,
				"task":       task,
				"result":     result.Output,
				"iterations": result.Iterations,
			}

			jsonResult, _ := json.Marshal(response)
			return string(jsonResult), nil
		},
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
