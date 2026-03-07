package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/arihant-dev/teach-me/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage teach-me configuration",
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Example: `  teach-me config set llm.provider anthropic
  teach-me config set llm.api_key sk-...
  teach-me config set server.port 8080`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := config.Set(&cfg, args[0], args[1]); err != nil {
			return err
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("set %s = %s\n", args[0], args[1])
		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Print current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		path, _ := config.Path()
		fmt.Printf("# %s\n\n", path)
		fmt.Printf("[llm]\n")
		fmt.Printf("  provider    = %q\n", cfg.LLM.Provider)
		fmt.Printf("  api_key     = %q\n", maskKey(cfg.LLM.APIKey))
		fmt.Printf("  model       = %q\n", cfg.LLM.Model)
		fmt.Printf("  stream      = %v\n", cfg.LLM.Stream)
		fmt.Printf("  temperature = %.2f\n", cfg.LLM.Temperature)
		fmt.Printf("  max_tokens  = %d\n", cfg.LLM.MaxTokens)
		fmt.Printf("\n[session]\n")
		fmt.Printf("  chunk_size    = %d\n", cfg.Session.ChunkSize)
		fmt.Printf("  chunk_overlap = %d\n", cfg.Session.ChunkOverlap)
		fmt.Printf("\n[server]\n")
		fmt.Printf("  port = %d\n", cfg.Server.Port)
		return nil
	},
}

func init() {
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configShowCmd)
}

// maskKey replaces all but the last 4 characters with asterisks.
func maskKey(key string) string {
	if len(key) <= 4 {
		return key
	}
	return "****" + key[len(key)-4:]
}
