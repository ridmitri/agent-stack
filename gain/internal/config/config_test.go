package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingConfigReturnsEmptyMap(t *testing.T) {
	useHome(t)

	variables, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(variables) != 0 {
		t.Fatalf("Load() = %#v, want empty map", variables)
	}
}

func TestSetAndGetPreserveVariables(t *testing.T) {
	useHome(t)

	if err := Set("WORKSPACE_PATH", "/Users/example/work"); err != nil {
		t.Fatalf("Set(WORKSPACE_PATH) error = %v", err)
	}
	if err := Set("EDITOR", "vim"); err != nil {
		t.Fatalf("Set(EDITOR) error = %v", err)
	}

	workspace, err := Get("WORKSPACE_PATH")
	if err != nil {
		t.Fatalf("Get(WORKSPACE_PATH) error = %v", err)
	}
	if workspace != "/Users/example/work" {
		t.Fatalf("Get(WORKSPACE_PATH) = %q", workspace)
	}
	variables, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if variables["EDITOR"] != "vim" || variables["WORKSPACE_PATH"] != workspace {
		t.Fatalf("Load() = %#v, want both values preserved", variables)
	}
}

func TestGetMissingVariable(t *testing.T) {
	useHome(t)

	_, err := Get("WORKSPACE_PATH")
	if !errors.Is(err, ErrVariableNotFound) {
		t.Fatalf("Get() error = %v, want ErrVariableNotFound", err)
	}
}

func TestLookupUsesEnvironmentBeforeConfig(t *testing.T) {
	home := useHome(t)
	if err := Set("WORKSPACE_PATH", "/configured/work"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	t.Setenv("WORKSPACE_PATH", "/environment/work")

	value, found, err := Lookup("WORKSPACE_PATH")
	if err != nil || !found || value != "/environment/work" {
		t.Fatalf("Lookup() = (%q, %t, %v), want environment value", value, found, err)
	}

	configFile := filepath.Join(home, filepath.FromSlash(configFile))
	if err := os.WriteFile(configFile, []byte("not json"), 0600); err != nil {
		t.Fatalf("write malformed config: %v", err)
	}
	value, found, err = Lookup("WORKSPACE_PATH")
	if err != nil || !found || value != "/environment/work" {
		t.Fatalf("Lookup() with malformed lower-precedence config = (%q, %t, %v), want environment value", value, found, err)
	}

	t.Setenv("WORKSPACE_PATH", "")
	_, _, err = Lookup("WORKSPACE_PATH")
	if err == nil || !strings.Contains(err.Error(), "parse Gain config") {
		t.Fatalf("Lookup() without environment value error = %v, want config parse error", err)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	invalidConfigs := []struct {
		name string
		body string
	}{
		{name: "array", body: `[]`},
		{name: "null object", body: `null`},
		{name: "non-string value", body: `{"WORKSPACE_PATH":42}`},
		{name: "null value", body: `{"WORKSPACE_PATH":null}`},
		{name: "lowercase name", body: `{"workspace_path":"/work"}`},
		{name: "empty value", body: `{"WORKSPACE_PATH":"  "}`},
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
	if err := Set("WORKSPACE_PATH", "/work"); err != nil {
		t.Fatalf("initial Set() error = %v", err)
	}

	if err := Set("workspace_path", "/other"); err == nil {
		t.Fatal("Set() with lowercase name succeeded")
	}
	if err := Set("EDITOR", " \t"); err == nil {
		t.Fatal("Set() with empty value succeeded")
	}

	value, err := Get("WORKSPACE_PATH")
	if err != nil || value != "/work" {
		t.Fatalf("Get(WORKSPACE_PATH) = (%q, %v), want original value", value, err)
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

	err := Set("WORKSPACE_PATH", "/work")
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
	err := save(path, map[string]string{"WORKSPACE_PATH": "/work"})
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
