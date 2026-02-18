package builtin

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"gogent/internal/tools"
)

func NewShellTool() *tools.Tool {
	return &tools.Tool{
		Name:        "execute_shell",
		Description: "Execute a shell command and return the output. Use for running system commands, scripts, or programs.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "The shell command to execute",
				},
				"timeout": map[string]any{
					"type":        "integer",
					"description": "Timeout in seconds (default: 30)",
				},
			},
			"required": []string{"command"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			command, ok := args["command"].(string)
			if !ok {
				return "", fmt.Errorf("command must be a string")
			}

			timeoutSec := 30
			if t, ok := args["timeout"].(float64); ok {
				timeoutSec = int(t)
			}

			var cmd *exec.Cmd
			if runtime.GOOS == "windows" {
				cmd = exec.CommandContext(ctx, "cmd", "/C", command)
			} else {
				cmd = exec.CommandContext(ctx, "bash", "-c", command)
			}

			ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
			defer cancel()

			output, err := cmd.CombinedOutput()
			if err != nil {
				return string(output), fmt.Errorf("command failed: %w", err)
			}

			return strings.TrimSpace(string(output)), nil
		},
	}
}
