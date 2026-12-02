package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontmatterCommandWritesJSON(t *testing.T) {
	content := []byte("---\nenabled: true\nnested:\n  nil: null\n  values: [1, two]\n---\nBody\n---\ninvalid: [yaml\n")
	path := filepath.Join(t.TempDir(), "input.md")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var stdout, stderr bytes.Buffer
	RootCmd.SetOut(&stdout)
	RootCmd.SetErr(&stderr)
	RootCmd.SetArgs([]string{"frontmatter", path})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("execute frontmatter: %v (stderr: %s)", err, stderr.String())
	}

	const want = "{\"enabled\":true,\"nested\":{\"nil\":null,\"values\":[1,\"two\"]}}\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
	actualContent, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read input after command: %v", err)
	}
	if !bytes.Equal(actualContent, content) {
		t.Errorf("input changed: got %q, want %q", actualContent, content)
	}
}

func TestFrontmatterCommandReturnsEmptyObjectWithoutMetadata(t *testing.T) {
	for _, markdown := range []string{"# Body\n---\nnot: frontmatter\n", "---\n---\nBody\n"} {
		path := filepath.Join(t.TempDir(), "input.md")
		if err := os.WriteFile(path, []byte(markdown), 0o600); err != nil {
			t.Fatalf("write input: %v", err)
		}
		var stdout bytes.Buffer
		RootCmd.SetOut(&stdout)
		RootCmd.SetArgs([]string{"frontmatter", path})
		if err := RootCmd.Execute(); err != nil {
			t.Fatalf("execute frontmatter: %v", err)
		}
		if stdout.String() != "{}\n" {
			t.Errorf("stdout = %q, want %q", stdout.String(), "{}\n")
		}
	}
}

func TestFrontmatterCommandErrorsLeaveStdoutEmpty(t *testing.T) {
	tests := []struct {
		name      string
		content   *string
		wantError string
	}{
		{
			name:      "missing file",
			wantError: "read Markdown file",
		},
		{
			name:      "invalid YAML",
			content:   stringPointer("---\nitems: [broken\n---\n"),
			wantError: "parse frontmatter",
		},
		{
			name:      "unterminated frontmatter",
			content:   stringPointer("---\ntitle: missing close\n"),
			wantError: "opening delimiter is not closed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.md")
			if test.content != nil {
				if err := os.WriteFile(path, []byte(*test.content), 0o600); err != nil {
					t.Fatalf("write input: %v", err)
				}
			}
			var stdout bytes.Buffer
			RootCmd.SetOut(&stdout)
			RootCmd.SetArgs([]string{"frontmatter", path})
			err := RootCmd.Execute()
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("execute error = %v, want substring %q", err, test.wantError)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout on error = %q, want empty", stdout.String())
			}
		})
	}
}

func TestFrontmatterCommandRejectsMisspelledAndInheritedCommands(t *testing.T) {
	for _, name := range []string{"fronmatter", "create", "update", "gitlab", "builderd"} {
		RootCmd.SetArgs([]string{name})
		if err := RootCmd.Execute(); err == nil {
			t.Errorf("execute %q succeeded, want unknown-command error", name)
		}
	}
}

func TestFrontmatterCommandRequiresExactlyOnePath(t *testing.T) {
	for _, args := range [][]string{{"frontmatter"}, {"frontmatter", "one.md", "two.md"}} {
		var stdout bytes.Buffer
		RootCmd.SetOut(&stdout)
		RootCmd.SetArgs(args)
		if err := RootCmd.Execute(); err == nil {
			t.Errorf("execute %v succeeded, want argument error", args)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout for %v = %q, want empty", args, stdout.String())
		}
	}
}

func TestFrontmatterCommandPropagatesOutputError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.md")
	if err := os.WriteFile(path, []byte("---\nkey: value\n---\n"), 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}
	writeErr := errors.New("output unavailable")
	RootCmd.SetOut(errorWriter{err: writeErr})
	RootCmd.SetArgs([]string{"frontmatter", path})
	if err := RootCmd.Execute(); !errors.Is(err, writeErr) {
		t.Fatalf("execute error = %v, want wrapped %v", err, writeErr)
	}
}

func stringPointer(value string) *string {
	return &value
}

type errorWriter struct {
	err error
}

func (writer errorWriter) Write([]byte) (int, error) {
	return 0, writer.err
}
