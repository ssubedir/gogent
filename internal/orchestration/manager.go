package orchestration

import (
	"context"
	"fmt"

	"gogent/internal/agent"
	"gogent/internal/llm"
	"gogent/internal/tools"
)

const ManagerSystemPrompt = `You are a Manager Agent that coordinates work between specialized workers.

Your job is to:
1. Analyze complex tasks and break them into subtasks
2. Delegate subtasks to the appropriate worker agents
3. Collect and synthesize results from workers
4. Provide a final answer to the user

Available workers:
%s

You have access to the "delegate" tool to assign work to workers:
- delegate(agent: string, task: string) - Assign a task to a worker

Guidelines:
- Break complex tasks into smaller, manageable subtasks
- Choose the most appropriate worker for each subtask
- You can delegate to multiple workers (they can work in parallel)
- Synthesize results from workers into a coherent final answer
- If a worker fails, try a different approach or worker
- Always provide a clear final answer after gathering all necessary information

When you have completed all subtasks and have a final answer, respond directly without using tools.`

type Manager struct {
	name     string
	agent    *agent.ReActAgent
	workers  map[string]agent.Agent
	registry *tools.Registry
	context  *Context
}

func NewManager(name string, provider llm.Provider, registry *tools.Registry) *Manager {
	m := &Manager{
		name:     name,
		workers:  make(map[string]agent.Agent),
		registry: registry,
		context:  NewContext(),
	}

	delegateTool := NewDelegateTool(m.workers, m.context)
	registry.Register(delegateTool)

	m.agent = agent.NewReActAgent(name, provider, registry).
		WithSystemPrompt(ManagerSystemPrompt)

	return m
}

func (m *Manager) Name() string {
	return m.name
}

func (m *Manager) RegisterWorker(worker agent.Agent) error {
	if _, exists := m.workers[worker.Name()]; exists {
		return fmt.Errorf("worker %q already registered", worker.Name())
	}
	m.workers[worker.Name()] = worker
	return nil
}

func (m *Manager) Run(ctx context.Context, task string) (*agent.Result, error) {
	workerList := m.formatWorkerList()
	systemPrompt := fmt.Sprintf(ManagerSystemPrompt, workerList)
	m.agent = m.agent.WithSystemPrompt(systemPrompt)

	return m.agent.Run(ctx, task)
}

func (m *Manager) formatWorkerList() string {
	var result string
	for name := range m.workers {
		result += fmt.Sprintf("- %s\n", name)
	}
	return result
}

func (m *Manager) Context() *Context {
	return m.context
}
