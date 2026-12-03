// Package config stores Gain's global environment-style variables.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const configFile = ".config/gain/config.json"

var (
	// ErrVariableNotFound reports that a variable has not been persisted.
	ErrVariableNotFound = errors.New("config variable not found")
	variableNamePattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
)

// Load reads and validates the global variable map. A missing file is an
// empty configuration; any other read or validation failure is returned.
func Load() (map[string]string, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("read Gain config %q: %w", path, err)
	}

	var variables map[string]string
	if err := json.Unmarshal(content, &variables); err != nil {
		return nil, fmt.Errorf("parse Gain config %q: %w", path, err)
	}
	if variables == nil {
		return nil, fmt.Errorf("validate Gain config %q: expected a JSON object", path)
	}
	for name, value := range variables {
		if err := validateName(name); err != nil {
			return nil, fmt.Errorf("validate Gain config %q: %w", path, err)
		}
		if err := validateValue(name, value); err != nil {
			return nil, fmt.Errorf("validate Gain config %q: %w", path, err)
		}
	}
	return variables, nil
}

// Get returns a persisted value without consulting the process environment.
func Get(name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}

	variables, err := Load()
	if err != nil {
		return "", err
	}
	value, ok := variables[name]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrVariableNotFound, name)
	}
	return value, nil
}

// Set persists one variable while preserving the other stored variables.
func Set(name, value string) error {
	if err := validateName(name); err != nil {
		return err
	}
	if err := validateValue(name, value); err != nil {
		return err
	}

	variables, err := Load()
	if err != nil {
		return err
	}
	variables[name] = value

	path, err := configPath()
	if err != nil {
		return err
	}
	return save(path, variables)
}

// Lookup resolves a nonempty process environment value before the persisted
// value. It returns found=false only when neither source defines the variable.
func Lookup(name string) (value string, found bool, err error) {
	if err := validateName(name); err != nil {
		return "", false, err
	}
	if value = os.Getenv(name); value != "" {
		return value, true, nil
	}

	variables, err := Load()
	if err != nil {
		return "", false, err
	}
	value, found = variables[name]
	return value, found, nil
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve Gain config home directory: %w", err)
	}
	return filepath.Join(home, filepath.FromSlash(configFile)), nil
}

func save(path string, variables map[string]string) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0755); err != nil {
		return fmt.Errorf("create Gain config directory %q: %w", directory, err)
	}

	content, err := json.MarshalIndent(variables, "", "  ")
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
	if !variableNamePattern.MatchString(name) {
		return fmt.Errorf("invalid config variable name %q: expected uppercase environment-variable syntax", name)
	}
	return nil
}

func validateValue(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("config variable %s must have a nonempty value", name)
	}
	return nil
}
