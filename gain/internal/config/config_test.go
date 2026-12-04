package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingConfigReturnsEmptyConfig(t *testing.T) {
	useHome(t)

	variables, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if variables != (Config{}) {
		t.Fatalf("Load() = %#v, want empty config", variables)
	}
}

func TestSetAndGetWorkspacePath(t *testing.T) {
	home := useHome(t)

	if err := Set("workspacePath", "/Users/example/work"); err != nil {
		t.Fatalf("Set(workspacePath) error = %v", err)
	}
	workspace, err := Get("workspacePath")
	if err != nil {
		t.Fatalf("Get(workspacePath) error = %v", err)
	}
	if workspace != "/Users/example/work" {
		t.Fatalf("Get(workspacePath) = %q", workspace)
	}
	variables, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if variables.WorkspacePath != workspace {
		t.Fatalf("Load() = %#v, want workspacePath preserved", variables)
	}
	content, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(configFile)))
	if err != nil || !strings.Contains(string(content), `"workspacePath"`) || strings.Contains(string(content), `"WORKSPACE_PATH"`) {
		t.Fatalf("saved config = %s, err = %v; want canonical workspacePath only", content, err)
	}
}

func TestGetMissingVariable(t *testing.T) {
	useHome(t)

	_, err := Get("workspacePath")
	if !errors.Is(err, ErrVariableNotFound) {
		t.Fatalf("Get() error = %v, want ErrVariableNotFound", err)
	}
	if !strings.Contains(err.Error(), "run gain config set workspacePath <path>") {
		t.Fatalf("Get() error = %v, want actionable set command", err)
	}
}

func TestRequireWorkspacePathReportsActionableMissingSetting(t *testing.T) {
	_, err := (Config{}).RequireWorkspacePath()
	if !errors.Is(err, ErrVariableNotFound) || !strings.Contains(err.Error(), "run gain config set workspacePath <path>") {
		t.Fatalf("RequireWorkspacePath() error = %v, want actionable missing setting", err)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	invalidConfigs := []struct {
		name string
		body string
	}{
		{name: "array", body: `[]`},
		{name: "null object", body: `null`},
		{name: "non-string value", body: `{"workspacePath":42}`},
		{name: "null value", body: `{"workspacePath":null}`},
		{name: "empty value", body: `{"workspacePath":""}`},
		{name: "blank value", body: `{"workspacePath":"  "}`},
		{name: "unsupported legacy key", body: `{"WORKSPACE_PATH":"/work"}`},
		{name: "unknown variable", body: `{"EDITOR":"vim"}`},
		{name: "unknown similarly named variable", body: `{"WORKSPACE_PATH_EXTRA":"/work"}`},
		{name: "malformed JSON", body: `{`},
	}

	for _, test := range invalidConfigs {
		t.Run(test.name, func(t *testing.T) {
			home := useHome(t)
			path := filepath.Join(home, filepath.FromSlash(configFile))
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatalf("create config directory: %v", err)
			}
			if err := os.WriteFile(path, []byte(test.body), 0600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("Load() error = %v, want error naming config path %q", err, path)
			}
		})
	}
}

func TestSetRejectsInvalidInput(t *testing.T) {
	useHome(t)
	if err := Set("workspacePath", "/work"); err != nil {
		t.Fatalf("initial Set() error = %v", err)
	}

	if err := Set("workspace_path", "/other"); err == nil {
		t.Fatal("Set() with lowercase name succeeded")
	}
	if err := Set("WORKSPACE_PATH", "/other"); err == nil {
		t.Fatal("Set() with unsupported legacy key succeeded")
	}
	if err := Set("workspacePath", " \t"); err == nil {
		t.Fatal("Set() with empty value succeeded")
	}

	value, err := Get("workspacePath")
	if err != nil || value != "/work" {
		t.Fatalf("Get(workspacePath) = (%q, %v), want original value", value, err)
	}
}

func TestSetDoesNotOverwriteInvalidConfig(t *testing.T) {
	for _, original := range [][]byte{
		[]byte("{broken"),
		[]byte(`{"workspacePath":"/new","WORKSPACE_PATH":"/old"}`),
		[]byte(`{"WORKSPACE_PATH":""}`),
	} {
		t.Run(string(original), func(t *testing.T) {
			home := useHome(t)
			path := filepath.Join(home, filepath.FromSlash(configFile))
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatalf("create config directory: %v", err)
			}
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatalf("write invalid config: %v", err)
			}

			if err := Set("workspacePath", "/work"); err == nil {
				t.Fatal("Set() with invalid existing config succeeded")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read config after Set(): %v", err)
			}
			if string(after) != string(original) {
				t.Fatalf("config after failed Set() = %q, want original %q", after, original)
			}
		})
	}
}

func TestLoadReportsReadFailure(t *testing.T) {
	home := useHome(t)
	path := filepath.Join(home, filepath.FromSlash(configFile))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatalf("create directory at config path: %v", err)
	}

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "read Gain config") || !strings.Contains(err.Error(), path) {
		t.Fatalf("Load() error = %v, want contextual read failure", err)
	}
}

func TestSaveReportsDirectoryCreationFailure(t *testing.T) {
	home := useHome(t)
	if err := os.WriteFile(filepath.Join(home, ".config"), []byte("file"), 0600); err != nil {
		t.Fatalf("create blocking config parent: %v", err)
	}

	path := filepath.Join(home, filepath.FromSlash(configFile))
	err := save(path, Config{WorkspacePath: "/work"})
	if err == nil || !strings.Contains(err.Error(), "create Gain config directory") {
		t.Fatalf("save() error = %v, want contextual directory creation failure", err)
	}
}

func useHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func TestGitWorktreesPathPersistenceAndValidation(t *testing.T) {
	home := useHome(t)
	if err := Set(GitWorktreesPath, "/worktrees"); err != nil {
		t.Fatal(err)
	}
	if err := Set(WorkspacePath, "/workspace"); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.GitWorktreesPath != "/worktrees" || cfg.WorkspacePath != "/workspace" {
		t.Fatalf("Load() = (%#v, %v), want both paths", cfg, err)
	}
	if value, err := Get(GitWorktreesPath); err != nil || value != "/worktrees" {
		t.Fatalf("Get() = (%q, %v), want worktrees path", value, err)
	}
	if err := Set(GitWorktreesPath, "  "); err == nil {
		t.Fatal("Set() accepted a blank worktrees path")
	}
	path := filepath.Join(home, filepath.FromSlash(configFile))
	content, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(content), `"gitWorktreesPath"`) {
		t.Fatalf("saved config = %s, err = %v; want gitWorktreesPath key", content, err)
	}
	for _, value := range []string{"null", "42", `""`, `"  "`} {
		body := `{"` + GitWorktreesPath + `":` + value + `}`
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(); err == nil {
			t.Fatalf("Load() accepted %s", body)
		}
	}
}
