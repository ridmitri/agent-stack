// Package eq discovers and ranks active workspace task directories.
package eq

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"gain/internal/config"
)

var discoveryExclusions = map[string]struct{}{
	".git":         {},
	".work":        {},
	"ignore":       {},
	"node_modules": {},
}

var taskExclusions = map[string]struct{}{
	"main":   {},
	"trash":  {},
	"ignore": {},
}

// ListTasks returns the absolute task-directory paths found under root, ordered
// by newest eligible file modification time, newest first. If root is empty,
// the workspace is selected from WORKSPACE_PATH, the global Gain config, and
// then ~/work.
func ListTasks(root string) ([]string, error) {
	workspace, err := resolveWorkspace(root)
	if err != nil {
		return nil, err
	}

	tasks, err := discoverTasks(workspace)
	if err != nil {
		return nil, err
	}

	ranked := make([]rankedTask, 0, len(tasks))
	for _, task := range tasks {
		modified, err := latestActivity(task)
		if err != nil {
			return nil, err
		}
		ranked = append(ranked, rankedTask{path: task, modified: modified})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].modified != ranked[j].modified {
			return ranked[i].modified > ranked[j].modified
		}
		return ranked[i].path < ranked[j].path
	})

	ordered := make([]string, len(ranked))
	for i, task := range ranked {
		ordered[i] = task.path
	}
	return ordered, nil
}

type rankedTask struct {
	path     string
	modified int64
}

func resolveWorkspace(root string) (string, error) {
	if root == "" {
		configuredRoot, found, err := config.Lookup("WORKSPACE_PATH")
		if err != nil {
			return "", fmt.Errorf("resolve workspace from WORKSPACE_PATH: %w", err)
		}
		if found {
			root = configuredRoot
		}
	}
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve default workspace home: %w", err)
		}
		root = filepath.Join(home, "work")
	}

	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("make workspace path %q absolute: %w", root, err)
	}
	physical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("resolve workspace path %q: %w", absolute, err)
	}
	info, err := os.Stat(physical)
	if err != nil {
		return "", fmt.Errorf("inspect workspace %q: %w", physical, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("workspace %q is not a directory", physical)
	}
	return physical, nil
}

func discoverTasks(workspace string) ([]string, error) {
	var tasks []string
	pending := []string{workspace}
	for len(pending) > 0 {
		directory := pending[len(pending)-1]
		pending = pending[:len(pending)-1]

		repository, err := isRepository(directory)
		if err != nil {
			return nil, err
		}
		if repository {
			found, err := tasksInWorkDirectory(filepath.Join(directory, ".work"))
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, found...)
			continue
		}

		entries, err := os.ReadDir(directory)
		if err != nil {
			return nil, fmt.Errorf("read discovery directory %q: %w", directory, err)
		}
		for _, entry := range entries {
			if _, excluded := discoveryExclusions[entry.Name()]; excluded {
				continue
			}
			child := filepath.Join(directory, entry.Name())
			isDirectory, err := isRealDirectory(child)
			if err != nil {
				return nil, fmt.Errorf("inspect discovery entry %q: %w", child, err)
			}
			if isDirectory {
				pending = append(pending, child)
			}
		}
	}
	return tasks, nil
}

func isRepository(directory string) (bool, error) {
	gitPath := filepath.Join(directory, ".git")
	_, err := os.Stat(gitPath)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("inspect repository marker %q: %w", gitPath, err)
}

func tasksInWorkDirectory(work string) ([]string, error) {
	info, err := os.Lstat(work)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("inspect task directory %q: %w", work, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, nil
	}

	entries, err := os.ReadDir(work)
	if err != nil {
		return nil, fmt.Errorf("read task directory %q: %w", work, err)
	}
	tasks := make([]string, 0, len(entries))
	for _, entry := range entries {
		if _, excluded := taskExclusions[entry.Name()]; excluded {
			continue
		}
		task := filepath.Join(work, entry.Name())
		isDirectory, err := isRealDirectory(task)
		if err != nil {
			return nil, fmt.Errorf("inspect task candidate %q: %w", task, err)
		}
		if isDirectory {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func isRealDirectory(path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	return info.Mode()&os.ModeSymlink == 0 && info.IsDir(), nil
}

func latestActivity(task string) (int64, error) {
	var newest int64
	hasFile := false
	pending := []string{task}
	for len(pending) > 0 {
		directory := pending[len(pending)-1]
		pending = pending[:len(pending)-1]

		isDirectory, err := isRealDirectory(directory)
		if err != nil {
			return 0, fmt.Errorf("inspect task activity directory %q: %w", directory, err)
		}
		if !isDirectory {
			return 0, fmt.Errorf("task activity path %q is not a real directory", directory)
		}
		entries, err := os.ReadDir(directory)
		if err != nil {
			return 0, fmt.Errorf("read task activity directory %q: %w", directory, err)
		}
		for _, entry := range entries {
			if entry.Name() == "ignore" {
				continue
			}
			path := filepath.Join(directory, entry.Name())
			info, err := os.Lstat(path)
			if err != nil {
				return 0, fmt.Errorf("inspect task activity entry %q: %w", path, err)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			if info.IsDir() {
				pending = append(pending, path)
				continue
			}
			if info.Mode().IsRegular() {
				modified := info.ModTime().Unix()
				if !hasFile || modified > newest {
					newest = modified
					hasFile = true
				}
			}
		}
	}
	if hasFile {
		return newest, nil
	}

	info, err := os.Lstat(task)
	if err != nil {
		return 0, fmt.Errorf("inspect empty task directory %q: %w", task, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return 0, fmt.Errorf("empty task path %q is not a real directory", task)
	}
	return info.ModTime().Unix(), nil
}
