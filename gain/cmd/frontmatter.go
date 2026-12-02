package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"gain/internal/frontmatter"
)

func init() {
	RootCmd.AddCommand(&cobra.Command{
		Use:   "frontmatter <markdown-file>",
		Short: "Print Markdown YAML frontmatter as JSON",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			content, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("read Markdown file %q: %w", args[0], err)
			}

			metadata, err := frontmatter.Parse(content)
			if err != nil {
				return fmt.Errorf("parse frontmatter in %q: %w", args[0], err)
			}

			output, err := json.Marshal(metadata)
			if err != nil {
				return fmt.Errorf("encode frontmatter as JSON: %w", err)
			}
			output = append(output, '\n')
			writer := command.OutOrStdout()
			written, err := writer.Write(output)
			if err != nil {
				return fmt.Errorf("write JSON output: %w", err)
			}
			if written != len(output) {
				return fmt.Errorf("write JSON output: %w", io.ErrShortWrite)
			}
			return nil
		},
	})
}
