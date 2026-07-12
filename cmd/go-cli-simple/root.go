package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "go-cli-simple",
		Short: "go-cli-simple prints Hello there!",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "Hello there!")
		},
	}
	return cmd
}

var rootCmd = newRootCmd()

func Execute() error {
	return rootCmd.Execute()
}

