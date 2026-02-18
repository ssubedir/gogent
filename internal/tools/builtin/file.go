package builtin

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gogent/internal/tools"
)

func NewReadFileTool() *tools.Tool {
	return &tools.Tool{
		Name:        "read_file",
		Description: "Read the contents of a file from the filesystem.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The absolute path to the file to read",
				},
				"offset": map[string]any{
					"type":        "integer",
					"description": "Line number to start reading from (0-based, optional)",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of lines to read (optional)",
				},
			},
			"required": []string{"path"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			path, ok := args["path"].(string)
			if !ok {
				return "", fmt.Errorf("path must be a string")
			}

			file, err := os.Open(path)
			if err != nil {
				return "", fmt.Errorf("failed to open file: %w", err)
			}
			defer file.Close()

			content, err := io.ReadAll(file)
			if err != nil {
				return "", fmt.Errorf("failed to read file: %w", err)
			}

			return string(content), nil
		},
	}
}

func NewWriteFileTool() *tools.Tool {
	return &tools.Tool{
		Name:        "write_file",
		Description: "Write content to a file, creating it if it doesn't exist or overwriting if it does.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The absolute path to the file to write",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "The content to write to the file",
				},
			},
			"required": []string{"path", "content"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			path, ok := args["path"].(string)
			if !ok {
				return "", fmt.Errorf("path must be a string")
			}
			content, ok := args["content"].(string)
			if !ok {
				return "", fmt.Errorf("content must be a string")
			}

			dir := filepath.Dir(path)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return "", fmt.Errorf("failed to create directory: %w", err)
			}

			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return "", fmt.Errorf("failed to write file: %w", err)
			}

			return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
		},
	}
}

func NewListFilesTool() *tools.Tool {
	return &tools.Tool{
		Name:        "list_files",
		Description: "List files and directories in a given path.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The directory path to list (defaults to current directory)",
				},
				"recursive": map[string]any{
					"type":        "boolean",
					"description": "Whether to list files recursively",
				},
			},
			"required": []string{},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			path, _ := args["path"].(string)
			if path == "" {
				path = "."
			}

			recursive := false
			if r, ok := args["recursive"].(bool); ok {
				recursive = r
			}

			var files []string

			if recursive {
				err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}
					rel, _ := filepath.Rel(path, p)
					if rel != "." {
						if info.IsDir() {
							files = append(files, rel+"/")
						} else {
							files = append(files, rel)
						}
					}
					return nil
				})
				if err != nil {
					return "", fmt.Errorf("failed to walk directory: %w", err)
				}
			} else {
				entries, err := os.ReadDir(path)
				if err != nil {
					return "", fmt.Errorf("failed to read directory: %w", err)
				}
				for _, entry := range entries {
					if entry.IsDir() {
						files = append(files, entry.Name()+"/")
					} else {
						files = append(files, entry.Name())
					}
				}
			}

			return strings.Join(files, "\n"), nil
		},
	}
}

func NewEditFileTool() *tools.Tool {
	return &tools.Tool{
		Name:        "edit_file",
		Description: "Edit a file by replacing a specific string with a new string.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The absolute path to the file to edit",
				},
				"old_string": map[string]any{
					"type":        "string",
					"description": "The exact string to replace",
				},
				"new_string": map[string]any{
					"type":        "string",
					"description": "The string to replace it with",
				},
			},
			"required": []string{"path", "old_string", "new_string"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			path, ok := args["path"].(string)
			if !ok {
				return "", fmt.Errorf("path must be a string")
			}
			oldString, ok := args["old_string"].(string)
			if !ok {
				return "", fmt.Errorf("old_string must be a string")
			}
			newString, ok := args["new_string"].(string)
			if !ok {
				return "", fmt.Errorf("new_string must be a string")
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return "", fmt.Errorf("failed to read file: %w", err)
			}

			newContent := strings.ReplaceAll(string(content), oldString, newString)
			if newContent == string(content) {
				return "No changes made - old_string not found", nil
			}

			if err := os.WriteFile(path, []byte(newContent), 0644); err != nil {
				return "", fmt.Errorf("failed to write file: %w", err)
			}

			return "File edited successfully", nil
		},
	}
}
