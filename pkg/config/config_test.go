package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("expected non-nil config")
	}

	if cfg.DefaultProvider != "openai" {
		t.Errorf("expected default provider 'openai', got %s", cfg.DefaultProvider)
	}

	if cfg.Providers == nil {
		t.Error("expected providers map to be initialized")
	}

	if _, ok := cfg.Providers["openai"]; !ok {
		t.Error("expected openai provider to exist")
	}
}

func TestConfigGetProvider(t *testing.T) {
	cfg := &Config{
		DefaultProvider: "default",
		Providers: map[string]Provider{
			"default": {APIKey: "key1", Model: "model1"},
			"custom":  {APIKey: "key2", Model: "model2"},
		},
	}

	p, ok := cfg.GetProvider("custom")
	if !ok {
		t.Error("expected to find custom provider")
	}
	if p.APIKey != "key2" {
		t.Errorf("expected API key 'key2', got %s", p.APIKey)
	}

	p, ok = cfg.GetProvider("")
	if !ok {
		t.Error("expected to find default provider")
	}
	if p.APIKey != "key1" {
		t.Errorf("expected default provider API key 'key1', got %s", p.APIKey)
	}

	_, ok = cfg.GetProvider("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent provider")
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	cfg := &Config{
		DefaultProvider: "test",
		Providers: map[string]Provider{
			"test": {
				APIKey:  "test-key",
				Model:   "test-model",
				BaseURL: "https://api.test.com",
			},
		},
		SkillsDirs: []string{"/skills"},
	}

	err := cfg.Save(configPath)
	if err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.DefaultProvider != "test" {
		t.Errorf("expected default provider 'test', got %s", loaded.DefaultProvider)
	}

	p, ok := loaded.GetProvider("test")
	if !ok {
		t.Fatal("expected to find test provider")
	}
	if p.APIKey != "test-key" {
		t.Errorf("expected API key 'test-key', got %s", p.APIKey)
	}
	if p.Model != "test-model" {
		t.Errorf("expected model 'test-model', got %s", p.Model)
	}
}

func TestConfigLoadInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")

	err := os.WriteFile(configPath, []byte("invalid: [yaml: structure"), 0644)
	if err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	_, err = Load(configPath)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestConfigLoadNonexistent(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestConfigExpandEnv(t *testing.T) {
	os.Setenv("TEST_API_KEY", "secret-key")
	os.Setenv("TEST_BASE_URL", "https://custom.api.com")
	defer os.Unsetenv("TEST_API_KEY")
	defer os.Unsetenv("TEST_BASE_URL")

	cfg := &Config{
		Providers: map[string]Provider{
			"test": {
				APIKey:  "$TEST_API_KEY",
				BaseURL: "$TEST_BASE_URL",
			},
		},
		MCPConfig: "$TEST_BASE_URL/mcp.json",
	}

	cfg.ExpandEnv()

	p := cfg.Providers["test"]
	if p.APIKey != "secret-key" {
		t.Errorf("expected expanded API key, got %s", p.APIKey)
	}

	if p.BaseURL != "https://custom.api.com" {
		t.Errorf("expected expanded base URL, got %s", p.BaseURL)
	}

	if cfg.MCPConfig != "https://custom.api.com/mcp.json" {
		t.Errorf("expected expanded MCP config, got %s", cfg.MCPConfig)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()

	if path == "" {
		t.Error("expected non-empty config path")
	}

	if !filepath.IsAbs(path) {
		t.Error("expected absolute path")
	}
}
