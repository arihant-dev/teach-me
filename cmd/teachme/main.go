package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "teach-me",
	Short: "A local-first learning tool powered by LLMs",
	Long: `Teach Me turns your Markdown notes into quizzes, fill-in-the-blanks,
short-answer questions, and Socratic dialogues — without your data
leaving your machine.

Point it at a Markdown file or directory, choose a mode, and learn.`,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(llmCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(quizCmd)
	rootCmd.AddCommand(versionCmd)
}
