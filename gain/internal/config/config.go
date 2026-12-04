// Package config stores Gain's typed global configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const configFile = ".config/gain/config.json"

// WorkspacePath is the persisted key for the workspace root used by eq.
const WorkspacePath = "workspacePath"

// GitWorktreesPath is the persisted key for the Git worktrees directory.
const GitWorktreesPath = "gitWorktreesPath"

// ErrVariableNotFound reports that a supported variable has no configured value.
var ErrVariableNotFound = errors.New("config variable not set")

// Config contains the configuration variables supported by Gain and their Go
// types. JSON decoding rejects keys and values that do not match this schema.
type Config struct {
	WorkspacePath    string `json:"workspacePath,omitempty"`
	GitWorktreesPath string `json:"gitWorktreesPath,omitempty"`
}

// Load reads and validates the typed configuration. A missing file is an
// empty configuration; any other read or validation failure is returned.
func Load() (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("read Gain config %q: %w", path, err)
	}

	var fileConfig struct {
		WorkspacePath    json.RawMessage `json:"workspacePath"`
		GitWorktreesPath json.RawMessage `json:"gitWorktreesPath"`
	}
	trimmed := bytes.TrimSpace(content)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Config{}, fmt.Errorf("validate Gain config %q: expected a JSON object", path)
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fileConfig); err != nil {
		return Config{}, fmt.Errorf("parse Gain config %q: %w", path, err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("unexpected data after JSON object")
		}
		return Config{}, fmt.Errorf("parse Gain config %q: %w", path, err)
	}
	var cfg Config
	for _, field := range []struct {
		name  string
		value json.RawMessage
	}{
		{WorkspacePath, fileConfig.WorkspacePath},
		{GitWorktreesPath, fileConfig.GitWorktreesPath},
	} {
		if len(field.value) == 0 {
			continue
		}
		value, err := decodePath(path, field.name, field.value)
		if err != nil {
			return Config{}, err
		}
		cfg.set(field.name, value)
	}
	return cfg, nil
}

func decodePath(path, name string, value json.RawMessage) (string, error) {
	if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return "", fmt.Errorf("validate Gain config %q: %s must be a string", path, name)
	}
	var result string
	if err := json.Unmarshal(value, &result); err != nil {
		return "", fmt.Errorf("validate Gain config %q: %s must be a string: %w", path, name, err)
	}
	if err := validateValue(name, result); err != nil {
		return "", fmt.Errorf("validate Gain config %q: %w", path, err)
	}
	return result, nil
}

// Get returns a persisted value without consulting the process environment.
func Get(name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}

	cfg, err := Load()
	if err != nil {
		return "", err
	}
	value, set := cfg.value(name)
	if !set {
		return "", missingValueError(name)
	}
	return value, nil
}

// Set persists one typed variable while preserving the other stored values.
func Set(name, value string) error {
	if err := validateName(name); err != nil {
		return err
	}
	if err := validateValue(name, value); err != nil {
		return err
	}

	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.set(name, value)

	path, err := configPath()
	if err != nil {
		return err
	}
	return save(path, cfg)
}

// RequireWorkspacePath returns the configured workspace root or an actionable
// error when it has not been set.
func (cfg Config) RequireWorkspacePath() (string, error) {
	if cfg.WorkspacePath == "" {
		return "", missingValueError(WorkspacePath)
	}
	return cfg.WorkspacePath, nil
}

func missingValueError(name string) error {
	return fmt.Errorf("%w: %s; run gain config set %s <path>", ErrVariableNotFound, name, name)
}

func (cfg Config) value(name string) (string, bool) {
	switch name {
	case WorkspacePath:
		return cfg.WorkspacePath, cfg.WorkspacePath != ""
	case GitWorktreesPath:
		return cfg.GitWorktreesPath, cfg.GitWorktreesPath != ""
	default:
		return "", false
	}
}

func (cfg *Config) set(name, value string) {
	switch name {
	case WorkspacePath:
		cfg.WorkspacePath = value
	case GitWorktreesPath:
		cfg.GitWorktreesPath = value
	}
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve Gain config home directory: %w", err)
	}
	return filepath.Join(home, filepath.FromSlash(configFile)), nil
}

func save(path string, cfg Config) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0755); err != nil {
		return fmt.Errorf("create Gain config directory %q: %w", directory, err)
	}

	content, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode Gain config %q: %w", path, err)
	}
	content = append(content, '\n')
	if err := os.WriteFile(path, content, 0600); err != nil {
		return fmt.Errorf("write Gain config %q: %w", path, err)
	}
	return nil
}

func validateName(name string) error {
	if name != WorkspacePath && name != GitWorktreesPath {
		return fmt.Errorf("unknown Gain config variable %q", name)
	}
	return nil
}

func validateValue(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("config variable %s must have a nonempty value", name)
	}
	return nil
}
