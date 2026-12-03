package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	gainconfig "gain/internal/config"
)

func init() {
	configCommand := &cobra.Command{
		Use:   "config",
		Short: "Set and retrieve global Gain variables",
		Run:   ShowUsage,
	}
	configCommand.AddCommand(&cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Persist a global Gain variable",
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := gainconfig.Set(args[0], args[1]); err != nil {
				return fmt.Errorf("set config variable %s: %w", args[0], err)
			}
			return nil
		},
	})
	configCommand.AddCommand(&cobra.Command{
		Use:   "get KEY",
		Short: "Print a persisted global Gain variable",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			value, err := gainconfig.Get(args[0])
			if err != nil {
				return fmt.Errorf("get config variable %s: %w", args[0], err)
			}

			output := []byte(value + "\n")
			written, err := command.OutOrStdout().Write(output)
			if err != nil {
				return fmt.Errorf("write config value: %w", err)
			}
			if written != len(output) {
				return fmt.Errorf("write config value: %w", io.ErrShortWrite)
			}
			return nil
		},
	})
	RootCmd.AddCommand(configCommand)
}
