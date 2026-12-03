package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"gain/internal/eq"
)

func init() {
	RootCmd.AddCommand(&cobra.Command{
		Use:   "eq [workspace-root]",
		Short: "List workspace tasks by recent activity",
		Args: func(command *cobra.Command, args []string) error {
			if len(args) > 1 {
				// Exit here so the usage status stays inside eq.
				fmt.Fprintf(command.ErrOrStderr(), "accepts at most one workspace root (got %d)\nUsage: %s\n", len(args), command.UseLine())
				os.Exit(2)
			}
			return nil
		},
		RunE: func(command *cobra.Command, args []string) error {
			root := ""
			if len(args) == 1 {
				root = args[0]
			}
			tasks, err := eq.ListTasks(root)
			if err != nil {
				return err
			}

			var output strings.Builder
			for _, task := range tasks {
				metadata := filepath.Join(task, ".meta."+filepath.Base(task)+".yml")
				output.WriteString(metadata)
				output.WriteByte('\n')
			}
			if output.Len() == 0 {
				return nil
			}

			data := []byte(output.String())
			writer := command.OutOrStdout()
			written, err := writer.Write(data)
			if err != nil {
				return err
			}
			if written != len(data) {
				return io.ErrShortWrite
			}
			return nil
		},
	})
}
