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

func TestVariablesDeclaresWorkspacePathAsString(t *testing.T) {
	variables := Variables()
	if len(variables) != 1 || variables[0] != (VariableDefinition{Name: "workspacePath", Type: StringType}) {
		t.Fatalf("Variables() = %#v, want workspacePath:string", variables)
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

func TestLoadReadsLegacyWorkspacePathAndSetMigratesIt(t *testing.T) {
	home := useHome(t)
	configFile := filepath.Join(home, filepath.FromSlash(configFile))
	if err := os.MkdirAll(filepath.Dir(configFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFile, []byte(`{"WORKSPACE_PATH":"/legacy/work"}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.WorkspacePath != "/legacy/work" {
		t.Fatalf("Load() = (%#v, %v), want legacy path", cfg, err)
	}
	if err := Set("workspacePath", "/new/work"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(configFile)
	if err != nil || !strings.Contains(string(content), `"workspacePath"`) || strings.Contains(string(content), `"WORKSPACE_PATH"`) {
		t.Fatalf("migrated config = %s, err = %v", content, err)
	}
}

func TestLoadRejectsConflictingWorkspaceKeys(t *testing.T) {
	home := useHome(t)
	path := filepath.Join(home, filepath.FromSlash(configFile))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"workspacePath":"/new","WORKSPACE_PATH":"/old"}`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("Load() error = %v, want conflicting key error", err)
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
		{name: "unknown variable", body: `{"EDITOR":"vim"}`},
		{name: "empty value", body: `{"workspacePath":"  "}`},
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
	if err := Set("workspacePath", " \t"); err == nil {
		t.Fatal("Set() with empty value succeeded")
	}

	value, err := Get("workspacePath")
	if err != nil || value != "/work" {
		t.Fatalf("Get(workspacePath) = (%q, %v), want original value", value, err)
	}
}

func TestSetDoesNotOverwriteMalformedConfig(t *testing.T) {
	home := useHome(t)
	path := filepath.Join(home, filepath.FromSlash(configFile))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	original := []byte("{broken")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatalf("write malformed config: %v", err)
	}

	err := Set("workspacePath", "/work")
	if err == nil {
		t.Fatal("Set() with malformed existing config succeeded")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config after Set(): %v", err)
	}
	if string(after) != string(original) {
		t.Fatalf("config after failed Set() = %q, want original %q", after, original)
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
