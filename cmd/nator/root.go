package main

import (
	"github.com/nator/internal/app"
	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	var edit bool
	var force bool

	cmd := &cobra.Command{
		Use:          "nator [name]",
		Short:        "Save current tmux session to a tmuxinator config file",
		SilenceUsage: true,
		Args:         cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a := app.New()
			return a.SaveSession(app.SaveSessionOption{
				Name:  args[0],
				Edit:  edit,
				Force: force,
			})
		},
	}

	cmd.Flags().BoolVarP(&edit, "edit", "e", false, "Open the config in your editor for refining")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Overwrite existing config file if it exists")

	return cmd
}

var rootCmd = newRootCmd()

func Execute() error {
	return rootCmd.Execute()
}
