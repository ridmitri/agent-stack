package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func evalPath(t *testing.T, p string) string {
	t.Helper()
	eval, err := filepath.EvalSymlinks(p)
	if err != nil {
		return p
	}
	return eval
}

func TestEQCommandWritesMetadataPathsByDefault(t *testing.T) {
	workspace := evalPath(t, t.TempDir())
	older := makeEQTask(t, workspace, "older", true)
	newer := makeEQTask(t, workspace, "newer", false)
	setEQActivity(t, older, time.Unix(1_700_000_000, 0))
	setEQActivity(t, newer, time.Unix(1_700_000_001, 0))
	oldMetadata := filepath.Join(older, ".meta.older.yml")
	if err := os.Chtimes(oldMetadata, time.Unix(1_600_000_000, 0), time.Unix(1_600_000_000, 0)); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if err := executeEQ(&stdout, &stderr, []string{"eq", workspace}); err != nil {
		t.Fatalf("execute eq: %v (stderr: %s)", err, stderr.String())
	}
	want := filepath.Join(newer, ".meta.newer.yml") + "\n" + filepath.Join(older, ".meta.older.yml") + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(newer, ".meta.newer.yml")); !os.IsNotExist(err) {
		t.Errorf("test expected metadata file to be absent, stat error = %v", err)
	}
}

func TestEQCommandSelectsWorkspaceByArgumentEnvironmentAndHome(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		envRoot    string
		home       string
		wantTaskID string
	}{
		{name: "explicit argument wins", args: []string{"eq", "ROOT"}, envRoot: "ENV", home: "HOME", wantTaskID: "explicit"},
		{name: "environment fallback", args: []string{"eq"}, envRoot: "ENV", home: "HOME", wantTaskID: "environment"},
		{name: "home work fallback", args: []string{"eq"}, home: "HOME", wantTaskID: "home"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base := evalPath(t, t.TempDir())
			root := filepath.Join(base, "root")
			envRoot := filepath.Join(base, "env")
			home := filepath.Join(base, "home")
			for _, path := range []string{root, envRoot, filepath.Join(home, "work")} {
				if err := os.MkdirAll(path, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(filepath.Join(path, ".git"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			makeEQTask(t, root, "explicit", false)
			makeEQTask(t, envRoot, "environment", false)
			makeEQTask(t, filepath.Join(home, "work"), "home", false)
			t.Setenv("WORKSPACE_PATH", "")
			t.Setenv("HOME", home)

			args := append([]string(nil), test.args...)
			for i := range args {
				if args[i] == "ROOT" {
					args[i] = root
				}
			}
			if test.envRoot != "" {
				t.Setenv("WORKSPACE_PATH", envRoot)
			}
			var stdout bytes.Buffer
			if err := executeEQ(&stdout, io.Discard, args); err != nil {
				t.Fatalf("execute eq: %v", err)
			}
			want := filepath.Join(testWorkspace(root, envRoot, home, test.wantTaskID), ".work", test.wantTaskID)
			if test.wantTaskID == "home" {
				want = filepath.Join(home, "work", ".work", test.wantTaskID)
			}
			want += string(os.PathSeparator) + ".meta." + test.wantTaskID + ".yml\n"
			if stdout.String() != want {
				t.Fatalf("stdout = %q, want %q", stdout.String(), want)
			}
		})
	}
}

func TestEQCommandEmptyResultsWriteNothing(t *testing.T) {
	workspace := evalPath(t, t.TempDir())
	if err := os.Mkdir(filepath.Join(workspace, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := executeEQ(&stdout, io.Discard, []string{"eq", workspace}); err != nil {
		t.Fatalf("execute empty eq: %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestEQCommandRejectsExcessArgumentsWithUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := executeEQ(&stdout, &stderr, []string{"eq", "one", "two"})
	var usageErr *EQUsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("execute error = %v, want EQUsageError", err)
	}
	if usageErr.ExitCode() != 2 {
		t.Errorf("EQ usage exit code = %d, want 2", usageErr.ExitCode())
	}
	if !strings.Contains(err.Error(), "Usage: gain eq [workspace-root]") {
		t.Errorf("usage error = %q, want command usage", err)
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("stdout/stderr = %q/%q, want both empty at Cobra boundary", stdout.String(), stderr.String())
	}
}

func TestEQCommandRejectsMetaFlag(t *testing.T) {
	var stdout bytes.Buffer
	err := executeEQ(&stdout, io.Discard, []string{"eq", "--meta"})
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("execute --meta error = %v, want unknown flag", err)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
}

func TestEQCommandReportsFilesystemErrorsBeforeOutput(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing")
	var stdout bytes.Buffer
	err := executeEQ(&stdout, io.Discard, []string{"eq", root})
	if err == nil || !strings.Contains(err.Error(), root) {
		t.Fatalf("execute invalid workspace error = %v, want contextual error containing %q", err, root)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
}

func TestEQCommandPropagatesOutputAndShortWriteErrors(t *testing.T) {
	workspace := t.TempDir()
	makeEQTask(t, workspace, "task", false)
	for _, test := range []struct {
		name   string
		writer io.Writer
		want   error
	}{
		{name: "write error", writer: errorWriter{err: errors.New("output unavailable")}, want: errors.New("output unavailable")},
		{name: "short write", writer: shortWriter{}, want: io.ErrShortWrite},
	} {
		t.Run(test.name, func(t *testing.T) {
			RootCmd.SetOut(test.writer)
			RootCmd.SetErr(io.Discard)
			RootCmd.SetArgs([]string{"eq", workspace})
			err := RootCmd.Execute()
			if err == nil || err.Error() != test.want.Error() {
				t.Fatalf("execute error = %v, want %v", err, test.want)
			}
		})
	}
}

func executeEQ(stdout, stderr io.Writer, args []string) error {
	RootCmd.SetOut(stdout)
	RootCmd.SetErr(stderr)
	RootCmd.SetArgs(args)
	return RootCmd.Execute()
}

func makeEQTask(t *testing.T, workspace, name string, createMetadata bool) string {
	t.Helper()
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(workspace, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(workspace, ".work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	task := filepath.Join(work, name)
	if err := os.MkdirAll(task, 0o755); err != nil {
		t.Fatal(err)
	}
	if createMetadata {
		path := filepath.Join(task, ".meta."+name+".yml")
		if err := os.WriteFile(path, []byte("metadata: true\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return evalPath(t, task)
}

func setEQActivity(t *testing.T, task string, modified time.Time) {
	t.Helper()
	path := filepath.Join(task, "activity")
	if err := os.WriteFile(path, []byte("activity"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func testWorkspace(root, envRoot, home, taskID string) string {
	switch taskID {
	case "explicit":
		return root
	case "environment":
		return envRoot
	default:
		return filepath.Join(home, "work")
	}
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) {
	return len(data) - 1, nil
}
