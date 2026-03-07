package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/arihant-dev/teach-me/internal/config"
)

func TestDefaults(t *testing.T) {
	cfg := config.Defaults()
	if cfg.LLM.Provider == "" {
		t.Error("default LLM provider must not be empty")
	}
	if cfg.Server.Port == 0 {
		t.Error("default server port must not be zero")
	}
	if cfg.Session.ChunkSize == 0 {
		t.Error("default chunk size must not be zero")
	}
}

func TestLoadCreatesDefaultFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.LLM.Provider == "" {
		t.Error("loaded config has empty provider")
	}

	// File should now exist.
	path := filepath.Join(tmp, ".teachme", "config.toml")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("config file not created: %v", err)
	}
}

func TestLoadRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg := config.Defaults()
	cfg.LLM.APIKey = "sk-test"
	cfg.Server.Port = 9999

	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("Load() after Save() error: %v", err)
	}
	if loaded.LLM.APIKey != "sk-test" {
		t.Errorf("api_key: got %q, want %q", loaded.LLM.APIKey, "sk-test")
	}
	if loaded.Server.Port != 9999 {
		t.Errorf("port: got %d, want %d", loaded.Server.Port, 9999)
	}
}

func TestSet(t *testing.T) {
	tests := []struct {
		key     string
		value   string
		check   func(config.Config) bool
		wantErr bool
	}{
		{"llm.provider", "anthropic", func(c config.Config) bool { return c.LLM.Provider == "anthropic" }, false},
		{"llm.api_key", "sk-abc", func(c config.Config) bool { return c.LLM.APIKey == "sk-abc" }, false},
		{"llm.model", "gpt-4o-mini", func(c config.Config) bool { return c.LLM.Model == "gpt-4o-mini" }, false},
		{"llm.stream", "false", func(c config.Config) bool { return !c.LLM.Stream }, false},
		{"llm.temperature", "0.5", func(c config.Config) bool { return c.LLM.Temperature == 0.5 }, false},
		{"llm.max_tokens", "2048", func(c config.Config) bool { return c.LLM.MaxTokens == 2048 }, false},
		{"session.chunk_size", "800", func(c config.Config) bool { return c.Session.ChunkSize == 800 }, false},
		{"session.chunk_overlap", "80", func(c config.Config) bool { return c.Session.ChunkOverlap == 80 }, false},
		{"server.port", "8080", func(c config.Config) bool { return c.Server.Port == 8080 }, false},
		{"unknown.key", "value", nil, true},
		{"llm.stream", "notabool", nil, true},
		{"server.port", "notanint", nil, true},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Helper()
			cfg := config.Defaults()
			err := config.Set(&cfg, tc.key, tc.value)
			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error for key=%q value=%q, got nil", tc.key, tc.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("Set() unexpected error: %v", err)
			}
			if !tc.check(cfg) {
				t.Errorf("Set(%q, %q) did not apply correctly", tc.key, tc.value)
			}
		})
	}
}
