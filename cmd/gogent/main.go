package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gogent/internal/agent"
	"gogent/internal/llm"
	"gogent/internal/mcp"
	"gogent/internal/orchestration"
	"gogent/internal/skills"
	"gogent/internal/tools"
	"gogent/internal/tools/builtin"
	"gogent/pkg/config"

	"github.com/spf13/cobra"
)

var (
	providerFlag string
	modelFlag    string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "gogent",
		Short: "GoGent - A ReAct agent with orchestration capabilities",
		Long: `GoGent is an AI agent that uses the ReAct (Reasoning and Acting) paradigm
with hierarchical orchestration to solve complex problems.`,
	}

	rootCmd.AddCommand(runCmd())
	rootCmd.AddCommand(toolsCmd())
	rootCmd.AddCommand(skillsCmd())
	rootCmd.AddCommand(mcpCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run [query]",
		Short: "Run the agent with a query",
		Args:  cobra.MaximumNArgs(1),
		Run:   runAgent,
	}

	cmd.Flags().StringVarP(&providerFlag, "provider", "p", "", "LLM provider")
	cmd.Flags().StringVarP(&modelFlag, "model", "m", "", "Model to use")

	return cmd
}

func toolsCmd() *cobra.Command {
	var filterSource string

	cmd := &cobra.Command{
		Use:   "tools",
		Short: "List all available tools",
		Run: func(cmd *cobra.Command, args []string) {
			ctx := context.Background()
			cfg := loadConfigOrDefault()
			registry, mcpManager := initTools(ctx, cfg)
			if mcpManager != nil {
				defer mcpManager.Close()
			}

			fmt.Println("Available Tools:")
			fmt.Println("================")

			builtinCount := 0
			mcpCount := 0

			for _, t := range registry.All() {
				if filterSource != "" && t.Source != filterSource {
					continue
				}
				fmt.Printf("\n%s [%s]\n", t.Name, t.Source)
				fmt.Printf("  %s\n", t.Description)
				if t.Source == "builtin" {
					builtinCount++
				} else {
					mcpCount++
				}
			}

			fmt.Printf("\n--- Summary ---\n")
			fmt.Printf("Builtin: %d\n", builtinCount)
			fmt.Printf("MCP: %d\n", mcpCount)
			fmt.Printf("Total: %d\n", builtinCount+mcpCount)
		},
	}

	cmd.Flags().StringVarP(&filterSource, "source", "s", "", "Filter by source (builtin, mcp:*)")

	return cmd
}

func skillsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skills",
		Short: "List all available skills",
		Run: func(cmd *cobra.Command, args []string) {
			cfg := loadConfigOrDefault()
			skillManager := initSkills(cfg)

			fmt.Println("Available Skills:")
			fmt.Println("=================")

			if len(skillManager.All()) == 0 {
				fmt.Println("No skills loaded.")
				fmt.Println("\nTo add skills, create SKILL.md files in:")
				for _, dir := range cfg.SkillsDirs {
					fmt.Printf("  - %s\n", dir)
				}
				return
			}

			for _, s := range skillManager.All() {
				fmt.Printf("\n%s\n", s.Name)
				fmt.Printf("  Path: %s\n", s.Path)
				fmt.Printf("  Description: %s\n", s.Description)
				if len(s.Triggers) > 0 {
					fmt.Printf("  Triggers: %v\n", s.Triggers)
				}
			}

			fmt.Printf("\n--- Total: %d skills ---\n", len(skillManager.All()))
		},
	}

	return cmd
}

func mcpCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "List MCP servers and their tools",
		Run: func(cmd *cobra.Command, args []string) {
			ctx := context.Background()
			cfg := loadConfigOrDefault()

			if cfg.MCPConfig == "" {
				fmt.Println("No MCP config specified.")
				return
			}

			if _, err := os.Stat(cfg.MCPConfig); os.IsNotExist(err) {
				fmt.Printf("MCP config not found: %s\n", cfg.MCPConfig)
				return
			}

			mcpManager := mcp.NewManager()
			if err := mcpManager.LoadConfig(cfg.MCPConfig); err != nil {
				fmt.Fprintf(os.Stderr, "Error loading MCP config: %v\n", err)
				return
			}

			fmt.Println("MCP Servers:")
			fmt.Println("============")

			fmt.Printf("\nConfig: %s\n\n", cfg.MCPConfig)

			if err := mcpManager.Connect(ctx); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
			}
			defer mcpManager.Close()

			servers := mcpManager.GetServers()
			if len(servers) == 0 {
				fmt.Println("No MCP servers configured.")
				return
			}

			for name, srv := range servers {
				fmt.Printf("\n[%s]\n", name)
				if srv.Command != "" {
					fmt.Printf("  Type: stdio\n")
					fmt.Printf("  Command: %s %v\n", srv.Command, srv.Args)
				} else if srv.URL != "" {
					fmt.Printf("  Type: %s\n", srv.Type)
					fmt.Printf("  URL: %s\n", srv.URL)
				}
			}

			tools := mcpManager.AllTools()
			fmt.Printf("\n--- MCP Tools: %d ---\n", len(tools))
		},
	}

	return cmd
}

func runAgent(cmd *cobra.Command, args []string) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var query string
	if len(args) > 0 {
		query = args[0]
		if len(args) > 1 {
			for _, arg := range args[1:] {
				query += " " + arg
			}
		}
	}

	cfg := loadConfigOrDefault()
	cfg.ExpandEnv()

	providerName := providerFlag
	if providerName == "" {
		providerName = cfg.DefaultProvider
	}

	provider, err := createProvider(providerName, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		printConfigHelp()
		os.Exit(1)
	}

	registry, mcpManager := initTools(ctx, cfg)
	if mcpManager != nil {
		defer mcpManager.Close()
	}

	_ = initSkills(cfg)

	runWithTUI(ctx, query, provider, registry)
}

func runWithTUI(ctx context.Context, initialQuery string, provider llm.Provider, registry *tools.Registry) {
	tuiOutput := agent.NewTViewOutput()

	agt := agent.NewReActAgent("gogent", provider, registry).
		WithOutput(tuiOutput)

	runQuery := func(ctx context.Context, query string) error {
		_, err := agt.Run(ctx, query)
		return err
	}

	tuiOutput.SetOnClear(func() {
		agt.ClearHistory()
	})

	if initialQuery != "" {
		tuiOutput.SetInitialQuery(initialQuery)
	}

	tuiOutput.RunChat(ctx, runQuery)
}

func loadConfigOrDefault() *config.Config {
	cfg, err := loadConfig()
	if err != nil {
		return config.DefaultConfig()
	}
	return cfg
}

func loadConfig() (*config.Config, error) {
	searchPaths := []string{
		".gogent.yaml",
		".gogent/config.yaml",
		"gogent.yaml",
		"config.yaml",
		config.DefaultConfigPath(),
	}

	for _, path := range searchPaths {
		if _, err := os.Stat(path); err == nil {
			return config.Load(path)
		}
	}

	return nil, fmt.Errorf("config file not found. Searched: %v", searchPaths)
}

func initTools(ctx context.Context, cfg *config.Config) (*tools.Registry, *mcp.Manager) {
	registry := tools.NewRegistry()

	registry.Register(builtin.NewShellTool())
	registry.Register(builtin.NewWebFetchTool())
	registry.Register(builtin.NewWebSearchTool())

	mcpManager := mcp.NewManager()
	hasFilesystemMCP := false

	if cfg.MCPConfig != "" {
		if _, err := os.Stat(cfg.MCPConfig); err == nil {
			if err := mcpManager.LoadConfig(cfg.MCPConfig); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: MCP config error: %v\n", err)
			} else {
				if err := mcpManager.Connect(ctx); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
				}
				for _, t := range mcpManager.AllTools() {
					registry.MustRegister(t)
					if t.Source == "mcp:filesystem" {
						hasFilesystemMCP = true
					}
				}
			}
		}
	}

	if !hasFilesystemMCP {
		registry.Register(builtin.NewReadFileTool())
		registry.Register(builtin.NewWriteFileTool())
		registry.Register(builtin.NewListFilesTool())
		registry.Register(builtin.NewEditFileTool())
	}

	return registry, mcpManager
}

func initSkills(cfg *config.Config) *skills.Manager {
	skillManager := skills.NewManager()
	for _, dir := range cfg.SkillsDirs {
		if _, err := os.Stat(dir); err == nil {
			if err := skillManager.AddSkillDir(dir); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Skills error: %v\n", err)
			}
		}
	}
	return skillManager
}

func createWorker(name, description string, provider llm.Provider, globalRegistry *tools.Registry) (*orchestration.Worker, error) {
	return orchestration.NewWorker(orchestration.WorkerConfig{
		Name:         name,
		Description:  description,
		SystemPrompt: fmt.Sprintf("You are a %s specialist. Use available tools to complete tasks.", name),
		Tools:        []string{"*"},
	}, provider, globalRegistry)
}

func createProvider(name string, cfg *config.Config) (llm.Provider, error) {
	provCfg, ok := cfg.GetProvider(name)
	if !ok {
		return nil, fmt.Errorf("provider %q not found in config", name)
	}

	model := modelFlag
	if model == "" {
		model = provCfg.Model
	}

	apiKey := provCfg.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}

	return llm.NewOpenAIProvider(llm.OpenAIConfig{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: provCfg.BaseURL,
	}), nil
}

func printConfigHelp() {
	fmt.Fprintln(os.Stderr, "To configure GoGent, create a config file:")
	fmt.Fprintln(os.Stderr, `
	default_provider: openai

	providers:
	openai:
		api_key: ${OPENAI_API_KEY}
		model: gpt-4o
	ollama:
		base_url: http://localhost:11434/v1
		model: llama3.2

	skills_dirs:
	- ./skills

	manager:
	model: gpt-4o

	mcp_config: ./mcp.json
	`)
}
