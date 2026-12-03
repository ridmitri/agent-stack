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

const legacyWorkspacePath = "WORKSPACE_PATH"

// ErrVariableNotFound reports that a supported variable has no configured value.
var ErrVariableNotFound = errors.New("config variable not set")

// ValueType identifies the value type accepted by a configuration variable.
type ValueType string

// StringType identifies configuration values stored as JSON strings.
const StringType ValueType = "string"

// VariableDefinition describes one supported configuration variable.
type VariableDefinition struct {
	Name string
	Type ValueType
}

var variableDefinitions = []VariableDefinition{
	{Name: WorkspacePath, Type: StringType},
}

// Config contains the configuration variables supported by Gain and their Go
// types. JSON decoding rejects keys and values that do not match this schema.
type Config struct {
	WorkspacePath string `json:"workspacePath,omitempty"`
}

// Variables returns the supported variable names and types.
func Variables() []VariableDefinition {
	return append([]VariableDefinition(nil), variableDefinitions...)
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

	var cfg Config
	trimmed := bytes.TrimSpace(content)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Config{}, fmt.Errorf("validate Gain config %q: expected a JSON object", path)
	}
	var fileConfig struct {
		WorkspacePath       json.RawMessage `json:"workspacePath"`
		LegacyWorkspacePath json.RawMessage `json:"WORKSPACE_PATH"`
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
	if len(fileConfig.WorkspacePath) > 0 && len(fileConfig.LegacyWorkspacePath) > 0 {
		var canonical, legacy string
		if err := json.Unmarshal(fileConfig.WorkspacePath, &canonical); err != nil {
			return Config{}, fmt.Errorf("validate Gain config %q: %s must be a string: %w", path, WorkspacePath, err)
		}
		if err := json.Unmarshal(fileConfig.LegacyWorkspacePath, &legacy); err != nil {
			return Config{}, fmt.Errorf("validate Gain config %q: %s must be a string: %w", path, legacyWorkspacePath, err)
		}
		if canonical != legacy {
			return Config{}, fmt.Errorf("validate Gain config %q: conflicting %s and legacy %s values", path, WorkspacePath, legacyWorkspacePath)
		}
	}
	valueJSON := fileConfig.WorkspacePath
	if len(valueJSON) == 0 {
		valueJSON = fileConfig.LegacyWorkspacePath
	}
	if len(valueJSON) > 0 {
		value := bytes.TrimSpace(valueJSON)
		if bytes.Equal(value, []byte("null")) {
			return Config{}, fmt.Errorf("validate Gain config %q: %s must be a string", path, WorkspacePath)
		}
		if err := json.Unmarshal(valueJSON, &cfg.WorkspacePath); err != nil {
			return Config{}, fmt.Errorf("validate Gain config %q: %s must be a string: %w", path, WorkspacePath, err)
		}
	}
	if err := validateConfig(cfg); err != nil {
		return Config{}, fmt.Errorf("validate Gain config %q: %w", path, err)
	}
	return cfg, nil
}

// Get returns a persisted value without consulting the process environment.
func Get(name string) (string, error) {
	definition, err := definition(name)
	if err != nil {
		return "", err
	}

	cfg, err := Load()
	if err != nil {
		return "", err
	}
	value, set := cfg.value(definition.Name)
	if !set {
		return "", missingValueError(name)
	}
	return value, nil
}

// Set persists one typed variable while preserving the other stored values.
func Set(name, value string) error {
	definition, err := definition(name)
	if err != nil {
		return err
	}
	if err := validateValue(definition, value); err != nil {
		return err
	}

	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.set(definition.Name, value)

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
	default:
		return "", false
	}
}

func (cfg *Config) set(name, value string) {
	switch name {
	case WorkspacePath:
		cfg.WorkspacePath = value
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

func definition(name string) (VariableDefinition, error) {
	for _, candidate := range variableDefinitions {
		if candidate.Name == name {
			return candidate, nil
		}
	}
	if name == legacyWorkspacePath {
		return VariableDefinition{}, fmt.Errorf("unknown Gain config variable %q; use %s", name, WorkspacePath)
	}
	return VariableDefinition{}, fmt.Errorf("unknown Gain config variable %q", name)
}

func validateConfig(cfg Config) error {
	if cfg.WorkspacePath != "" {
		definition, _ := definition(WorkspacePath)
		return validateValue(definition, cfg.WorkspacePath)
	}
	return nil
}

func validateValue(variable VariableDefinition, value string) error {
	switch variable.Type {
	case StringType:
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("config variable %s must have a nonempty value", variable.Name)
		}
	default:
		return fmt.Errorf("unsupported type %q for config variable %s", variable.Type, variable.Name)
	}
	return nil
}
