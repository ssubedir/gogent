package orchestration

import (
	"context"
	"fmt"

	"gogent/internal/agent"
	"gogent/internal/llm"
	"gogent/internal/tools"
)

type WorkerConfig struct {
	Name         string          `yaml:"name"`
	Description  string          `yaml:"description"`
	SystemPrompt string          `yaml:"system_prompt"`
	Tools        []string        `yaml:"tools"`
	Provider     llm.Provider    `yaml:"-"`
	Registry     *tools.Registry `yaml:"-"`
}

type Worker struct {
	name        string
	description string
	agent       *agent.ReActAgent
	registry    *tools.Registry
}

func NewWorker(cfg WorkerConfig, provider llm.Provider, globalRegistry *tools.Registry) (*Worker, error) {
	workerRegistry := tools.NewRegistry()

	for _, toolName := range cfg.Tools {
		if toolName == "*" {
			for _, t := range globalRegistry.All() {
				workerRegistry.Register(t)
			}
			break
		}

		tool, ok := globalRegistry.Get(toolName)
		if !ok {
			return nil, fmt.Errorf("tool %q not found in global registry", toolName)
		}
		workerRegistry.Register(tool)
	}

	agt := agent.NewReActAgent(cfg.Name, provider, workerRegistry)

	if cfg.SystemPrompt != "" {
		agt = agt.WithSystemPrompt(cfg.SystemPrompt)
	}

	return &Worker{
		name:        cfg.Name,
		description: cfg.Description,
		agent:       agt,
		registry:    workerRegistry,
	}, nil
}

func (w *Worker) Name() string {
	return w.name
}

func (w *Worker) Description() string {
	return w.description
}

func (w *Worker) Run(ctx context.Context, task string) (*agent.Result, error) {
	return w.agent.Run(ctx, task)
}

func (w *Worker) Registry() *tools.Registry {
	return w.registry
}
