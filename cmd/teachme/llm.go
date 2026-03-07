package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var llmCmd = &cobra.Command{
	Use:   "llm",
	Short: "LLM provider utilities",
}

var llmTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Send a test message to the configured LLM provider and stream the response",
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO(P2.5): implement smoke test against configured provider
		fmt.Println("llm test not yet implemented — coming in Phase 2")
		return nil
	},
}

func init() {
	llmCmd.AddCommand(llmTestCmd)
}
