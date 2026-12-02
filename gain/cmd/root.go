package cmd

import "github.com/spf13/cobra"

// RootCmd is the help-first entry point for gain.
var RootCmd = &cobra.Command{
	Use:           "gain",
	Short:         "Small command-line tools",
	Run:           ShowUsage,
	SilenceErrors: true,
	SilenceUsage:  true,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

// RootCommand constructs a parent command and links it to parent.
func RootCommand(use string, parent *cobra.Command) *cobra.Command {
	c := &cobra.Command{
		Use: use,
		Run: ShowUsage,
	}
	parent.AddCommand(c)
	return c
}

// ShowUsage displays the command's help.
func ShowUsage(cmd *cobra.Command, _ []string) {
	_ = cmd.Help()
}
