// Package config loads and persists application configuration at ~/.teachme/config.toml.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/BurntSushi/toml"
)

const configDir = ".teachme"
const configFile = "config.toml"

// Config is the root configuration structure.
type Config struct {
	LLM     LLMConfig     `toml:"llm"`
	Session SessionConfig `toml:"session"`
	Server  ServerConfig  `toml:"server"`
}

// LLMConfig holds LLM provider settings.
type LLMConfig struct {
	Provider    string  `toml:"provider"`
	APIKey      string  `toml:"api_key"`
	Model       string  `toml:"model"`
	Stream      bool    `toml:"stream"`
	Temperature float32 `toml:"temperature"`
	MaxTokens   int     `toml:"max_tokens"`
}

// SessionConfig controls chunker behaviour for each quiz session.
type SessionConfig struct {
	ChunkSize    int `toml:"chunk_size"`
	ChunkOverlap int `toml:"chunk_overlap"`
}

// ServerConfig controls the embedded HTTP server.
type ServerConfig struct {
	Port int `toml:"port"`
}

// Defaults returns a Config populated with sensible default values.
func Defaults() Config {
	return Config{
		LLM: LLMConfig{
			Provider:    "openai",
			Model:       "gpt-4o",
			Stream:      true,
			Temperature: 0.7,
			MaxTokens:   4096,
		},
		Session: SessionConfig{
			ChunkSize:    1500,
			ChunkOverlap: 150,
		},
		Server: ServerConfig{
			Port: 7337,
		},
	}
}

// Path returns the absolute path to the config file.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}
	return filepath.Join(home, configDir, configFile), nil
}

// Load reads the config file (creating it with defaults if absent) and returns
// the populated Config.
func Load() (Config, error) {
	cfg := Defaults()

	path, err := Path()
	if err != nil {
		return cfg, err
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		// First run: persist defaults so the user can hand-edit the file.
		if err := Save(cfg); err != nil {
			return cfg, fmt.Errorf("write default config: %w", err)
		}
		return cfg, nil
	}

	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes cfg to disk, creating parent directories as needed.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("open config for writing: %w", err)
	}
	defer f.Close()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return nil
}

// Set applies a dot-separated key/value pair to cfg.
// Supported keys:
//
//	llm.provider, llm.api_key, llm.model, llm.stream, llm.temperature, llm.max_tokens
//	session.chunk_size, session.chunk_overlap
//	server.port
func Set(cfg *Config, key, value string) error {
	switch key {
	// LLM
	case "llm.provider":
		cfg.LLM.Provider = value
	case "llm.api_key":
		cfg.LLM.APIKey = value
	case "llm.model":
		cfg.LLM.Model = value
	case "llm.stream":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("llm.stream must be true or false")
		}
		cfg.LLM.Stream = b
	case "llm.temperature":
		f, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return fmt.Errorf("llm.temperature must be a decimal number")
		}
		cfg.LLM.Temperature = float32(f)
	case "llm.max_tokens":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("llm.max_tokens must be an integer")
		}
		cfg.LLM.MaxTokens = n
	// Session
	case "session.chunk_size":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("session.chunk_size must be an integer")
		}
		cfg.Session.ChunkSize = n
	case "session.chunk_overlap":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("session.chunk_overlap must be an integer")
		}
		cfg.Session.ChunkOverlap = n
	// Server
	case "server.port":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("server.port must be an integer")
		}
		cfg.Server.Port = n
	default:
		return fmt.Errorf("unknown config key %q\n\nSupported keys:\n  llm.provider  llm.api_key  llm.model  llm.stream  llm.temperature  llm.max_tokens\n  session.chunk_size  session.chunk_overlap\n  server.port", key)
	}
	return nil
}
