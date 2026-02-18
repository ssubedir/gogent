package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"gogent/internal/tools"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

type ServerConfig struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

type Manager struct {
	mu         sync.RWMutex
	clients    map[string]*client.Client
	tools      map[string]*tools.Tool
	serverCfgs map[string]ServerConfig
}

func NewManager() *Manager {
	return &Manager{
		clients:    make(map[string]*client.Client),
		tools:      make(map[string]*tools.Tool),
		serverCfgs: make(map[string]ServerConfig),
	}
}

func (m *Manager) LoadConfig(configPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read MCP config: %w", err)
	}

	var cfg struct {
		Servers map[string]ServerConfig `json:"servers"`
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("failed to parse MCP config: %w", err)
	}

	m.mu.Lock()
	for name, serverCfg := range cfg.Servers {
		m.serverCfgs[name] = serverCfg
	}
	m.mu.Unlock()

	return nil
}

func (m *Manager) Connect(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errors []error

	for name, cfg := range m.serverCfgs {
		if _, exists := m.clients[name]; exists {
			continue
		}

		var c *client.Client
		var err error

		serverType := cfg.Type
		if serverType == "" {
			if cfg.Command != "" {
				serverType = "stdio"
			} else if cfg.URL != "" {
				serverType = "sse"
			}
		}

		switch serverType {
		case "stdio", "":
			c, err = m.connectStdio(ctx, name, cfg)
		case "sse", "http":
			c, err = m.connectSSE(ctx, name, cfg)
		case "streamable":
			c, err = m.connectStreamableHTTP(ctx, name, cfg)
		default:
			err = fmt.Errorf("unsupported MCP server type: %s", serverType)
		}

		if err != nil {
			errors = append(errors, fmt.Errorf("%s: %w", name, err))
			continue
		}

		m.clients[name] = c

		if err := m.discoverTools(ctx, name, c); err != nil {
			errors = append(errors, fmt.Errorf("%s: failed to discover tools: %w", name, err))
			continue
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("MCP connection errors: %v", errors)
	}

	return nil
}

func (m *Manager) connectStdio(ctx context.Context, name string, cfg ServerConfig) (*client.Client, error) {
	env := os.Environ()
	for k, v := range cfg.Env {
		env = append(env, fmt.Sprintf("%s=%s", k, os.ExpandEnv(v)))
	}

	c, err := client.NewStdioMCPClient(cfg.Command, env, cfg.Args...)
	if err != nil {
		return nil, fmt.Errorf("failed to create stdio MCP client for %s: %w", name, err)
	}

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "gogent",
		Version: "1.0.0",
	}

	if _, err := c.Initialize(ctx, initRequest); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to initialize MCP client %s: %w", name, err)
	}

	return c, nil
}

func (m *Manager) connectSSE(ctx context.Context, name string, cfg ServerConfig) (*client.Client, error) {
	opts := []transport.ClientOption{}
	if len(cfg.Headers) > 0 {
		headers := make(map[string]string)
		for k, v := range cfg.Headers {
			headers[k] = os.ExpandEnv(v)
		}
		opts = append(opts, client.WithHeaders(headers))
	}

	c, err := client.NewSSEMCPClient(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create SSE MCP client for %s: %w", name, err)
	}

	if err := c.Start(ctx); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to start SSE MCP client for %s: %w", name, err)
	}

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "gogent",
		Version: "1.0.0",
	}

	if _, err := c.Initialize(ctx, initRequest); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to initialize SSE MCP client %s: %w", name, err)
	}

	return c, nil
}

func (m *Manager) connectStreamableHTTP(ctx context.Context, name string, cfg ServerConfig) (*client.Client, error) {
	opts := []transport.StreamableHTTPCOption{}
	if len(cfg.Headers) > 0 {
		headers := make(map[string]string)
		for k, v := range cfg.Headers {
			headers[k] = os.ExpandEnv(v)
		}
	}

	c, err := client.NewStreamableHttpClient(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create streamable HTTP MCP client for %s: %w", name, err)
	}

	if err := c.Start(ctx); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to start HTTP MCP client for %s: %w", name, err)
	}

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "gogent",
		Version: "1.0.0",
	}

	if _, err := c.Initialize(ctx, initRequest); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to initialize HTTP MCP client %s: %w", name, err)
	}

	return c, nil
}

func (m *Manager) discoverTools(ctx context.Context, serverName string, c *client.Client) error {
	listReq := mcp.ListToolsRequest{}
	toolsResult, err := c.ListTools(ctx, listReq)
	if err != nil {
		return fmt.Errorf("failed to list tools: %w", err)
	}

	for _, tool := range toolsResult.Tools {
		t := m.convertMCPTool(serverName, tool, c)
		m.tools[t.Name] = t
	}

	return nil
}

func (m *Manager) convertMCPTool(serverName string, tool mcp.Tool, c *client.Client) *tools.Tool {
	params := map[string]any{
		"type":       tool.InputSchema.Type,
		"properties": tool.InputSchema.Properties,
	}
	if len(tool.InputSchema.Required) > 0 {
		params["required"] = tool.InputSchema.Required
	}
	if len(tool.InputSchema.Defs) > 0 {
		params["$defs"] = tool.InputSchema.Defs
	}

	mcpToolName := "mcp_" + tool.Name

	return &tools.Tool{
		Name:        mcpToolName,
		Description: fmt.Sprintf("[MCP:%s] %s", serverName, tool.Description),
		Parameters:  params,
		Source:      fmt.Sprintf("mcp:%s", serverName),
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			callReq := mcp.CallToolRequest{}
			callReq.Params.Name = tool.Name
			callReq.Params.Arguments = args

			result, err := c.CallTool(ctx, callReq)
			if err != nil {
				return "", fmt.Errorf("MCP tool call failed: %w", err)
			}

			if len(result.Content) == 0 {
				return "", nil
			}

			var outputs []string
			for _, content := range result.Content {
				if textContent, ok := content.(mcp.TextContent); ok {
					outputs = append(outputs, textContent.Text)
				}
			}

			return joinOutputs(outputs), nil
		},
	}
}

func joinOutputs(outputs []string) string {
	result := ""
	for i, output := range outputs {
		if i > 0 {
			result += "\n"
		}
		result += output
	}
	return result
}

func (m *Manager) AllTools() []*tools.Tool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	toolList := make([]*tools.Tool, 0, len(m.tools))
	for _, t := range m.tools {
		toolList = append(toolList, t)
	}
	return toolList
}

func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for name, c := range m.clients {
		if err := c.Close(); err != nil {
			lastErr = fmt.Errorf("failed to close MCP client %s: %w", name, err)
		}
	}

	m.clients = make(map[string]*client.Client)
	return lastErr
}

func (m *Manager) GetServers() map[string]ServerConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]ServerConfig, len(m.serverCfgs))
	for k, v := range m.serverCfgs {
		result[k] = v
	}
	return result
}

func (m *Manager) GetConnectedServers() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	servers := make([]string, 0, len(m.clients))
	for name := range m.clients {
		servers = append(servers, name)
	}
	return servers
}
