package cmd

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"gain/internal/eq"
)

// EQUsageError reports invalid positional arguments for the eq command.
type EQUsageError struct {
	Message string
}

func (err *EQUsageError) Error() string { return err.Message }

// ExitCode is the process status used for EQ command usage errors.
func (err *EQUsageError) ExitCode() int { return 2 }

func init() {
	RootCmd.AddCommand(&cobra.Command{
		Use:   "eq [workspace-root]",
		Short: "List workspace tasks by recent activity",
		Args: func(command *cobra.Command, args []string) error {
			if len(args) > 1 {
				return &EQUsageError{
					Message: fmt.Sprintf("accepts at most one workspace root (got %d)\nUsage: %s", len(args), command.UseLine()),
				}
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
