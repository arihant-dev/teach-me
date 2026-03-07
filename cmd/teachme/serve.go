package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the local web UI server",
	Long:  `Starts an HTTP server and serves the embedded web UI at http://localhost:<port>.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO(P8): implement server startup
		fmt.Println("web server not yet implemented — coming in Phase 8")
		return nil
	},
}
