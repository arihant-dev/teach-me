package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var quizCmd = &cobra.Command{
	Use:   "quiz",
	Short: "Start a quiz session from Markdown notes",
	Long: `Generate questions from a Markdown file or directory and start an
interactive session in the terminal.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO(P4): implement quiz engine
		fmt.Println("quiz engine not yet implemented — coming in Phase 4")
		return nil
	},
}
