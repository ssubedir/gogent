package orchestration

import (
	"sync"
)

type Context struct {
	mu        sync.RWMutex
	Variables map[string]any
	Artifacts map[string][]byte
	Logs      []LogEntry
}

type LogEntry struct {
	Agent   string
	Message string
	Level   string
}

func NewContext() *Context {
	return &Context{
		Variables: make(map[string]any),
		Artifacts: make(map[string][]byte),
		Logs:      []LogEntry{},
	}
}

func (c *Context) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Variables[key] = value
}

func (c *Context) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.Variables[key]
	return v, ok
}

func (c *Context) SetArtifact(name string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Artifacts[name] = data
}

func (c *Context) GetArtifact(name string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	data, ok := c.Artifacts[name]
	return data, ok
}

func (c *Context) Log(agent, level, message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Logs = append(c.Logs, LogEntry{
		Agent:   agent,
		Level:   level,
		Message: message,
	})
}
