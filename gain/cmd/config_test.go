package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigSetAndGetPersistedVariable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	var stdout, stderr bytes.Buffer
	if err := executeConfig(&stdout, &stderr, []string{"config", "set", "workspacePath", "/Users/example/work"}); err != nil {
		t.Fatalf("execute config set: %v (stderr: %s)", err, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("set stdout = %q, want empty", stdout.String())
	}

	path := filepath.Join(home, ".config", "gain", "config.json")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config file: %v", err)
	}
	var values map[string]string
	if err := json.Unmarshal(content, &values); err != nil {
		t.Fatalf("parse config file: %v", err)
	}
	if values["workspacePath"] != "/Users/example/work" {
		t.Fatalf("config workspacePath = %q", values["workspacePath"])
	}

	stdout.Reset()
	if err := executeConfig(&stdout, &stderr, []string{"config", "get", "workspacePath"}); err != nil {
		t.Fatalf("execute config get: %v (stderr: %s)", err, stderr.String())
	}
	if stdout.String() != "/Users/example/work\n" {
		t.Fatalf("get stdout = %q, want persisted value with newline", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

func TestConfigCommandsRejectInvalidArgumentsWithoutWriting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, args := range [][]string{
		{"config", "set"},
		{"config", "set", "workspacePath", "/work", "extra"},
		{"config", "get"},
		{"config", "get", "workspacePath", "extra"},
	} {
		var stdout bytes.Buffer
		if err := executeConfig(&stdout, io.Discard, args); err == nil {
			t.Errorf("execute %v succeeded, want argument error", args)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout for %v = %q, want empty", args, stdout.String())
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "gain", "config.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("config file stat error = %v, want no file", err)
	}
}

func TestConfigGetReportsMissingKeyAndMalformedConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, test := range []struct {
		name      string
		prepare   func(t *testing.T)
		wantError string
	}{
		{
			name:      "missing key",
			wantError: "config variable not set: workspacePath; run gain config set workspacePath <path>",
		},
		{
			name: "malformed file",
			prepare: func(t *testing.T) {
				path := filepath.Join(home, ".config", "gain", "config.json")
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			wantError: "validate Gain config",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.prepare != nil {
				test.prepare(t)
			}
			var stdout bytes.Buffer
			err := executeConfig(&stdout, io.Discard, []string{"config", "get", "workspacePath"})
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("execute config get error = %v, want %q", err, test.wantError)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout on error = %q, want empty", stdout.String())
			}
		})
	}
}

func TestConfigGetPropagatesOutputAndShortWriteErrors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := executeConfig(io.Discard, io.Discard, []string{"config", "set", "workspacePath", "/work"}); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	writeErr := errors.New("output unavailable")
	for _, test := range []struct {
		name   string
		writer io.Writer
		want   error
	}{
		{name: "write error", writer: errorWriter{err: writeErr}, want: writeErr},
		{name: "short write", writer: shortWriter{}, want: io.ErrShortWrite},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := executeConfig(test.writer, io.Discard, []string{"config", "get", "workspacePath"}); !errors.Is(err, test.want) {
				t.Fatalf("execute config get error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestConfigHelpListsSetAndGet(t *testing.T) {
	var stdout bytes.Buffer
	if err := executeConfig(&stdout, io.Discard, []string{"config", "--help"}); err != nil {
		t.Fatalf("execute config help: %v", err)
	}
	for _, want := range []string{"\n  set ", "\n  get "} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("config help missing %q in %q", want, stdout.String())
		}
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{args: []string{"config", "set", "--help"}, want: "gain config set KEY VALUE"},
		{args: []string{"config", "get", "--help"}, want: "gain config get KEY"},
	} {
		stdout.Reset()
		if err := executeConfig(&stdout, io.Discard, test.args); err != nil {
			t.Errorf("execute %v: %v", test.args, err)
		}
		if !strings.Contains(stdout.String(), test.want) {
			t.Errorf("help for %v missing %q in %q", test.args, test.want, stdout.String())
		}
	}
}

func executeConfig(stdout, stderr io.Writer, args []string) error {
	RootCmd.SetOut(stdout)
	RootCmd.SetErr(stderr)
	RootCmd.SetArgs(args)
	return RootCmd.Execute()
}
