package eq

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"gain/internal/config"
)

func evalPath(t *testing.T, p string) string {
	t.Helper()
	eval, err := filepath.EvalSymlinks(p)
	if err != nil {
		return p
	}
	return eval
}

func TestListTasksWorkspaceSelectionAndPhysicalRoot(t *testing.T) {
	workspace := evalPath(t, filepath.Join(t.TempDir(), "workspace"))
	makeRepository(t, workspace, true)
	wantTask := makeTask(t, workspace, "explicit")

	envWorkspace := evalPath(t, filepath.Join(t.TempDir(), "environment"))
	makeRepository(t, envWorkspace, false)
	makeTask(t, envWorkspace, "environment")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("WORKSPACE_PATH", envWorkspace)

	got, err := ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	assertPaths(t, got, wantTask)

	link := evalPath(t, filepath.Join(t.TempDir(), "workspace-link"))
	if err := os.Symlink(workspace, link); err != nil {
		t.Skipf("directory symlinks are unavailable: %v", err)
	}
	got, err = ListTasks(link)
	if err != nil {
		t.Fatal(err)
	}
	assertPaths(t, got, wantTask)

	got, err = ListTasks("")
	if err == nil || !strings.Contains(err.Error(), "run gain config set workspacePath <path>") {
		t.Fatalf("ListTasks() without explicit/configured workspace error = %v, want actionable missing setting", err)
	}
	if len(got) != 0 {
		t.Fatalf("ListTasks() without workspace = %v, want no tasks", got)
	}
}

func TestListTasksIgnoresEnvironmentAndHomeWorkFallbacks(t *testing.T) {
	home := evalPath(t, t.TempDir())
	workspace := filepath.Join(home, "work")
	makeRepository(t, workspace, false)
	makeTask(t, workspace, "home-task")
	t.Setenv("HOME", home)
	t.Setenv("WORKSPACE_PATH", workspace)

	_, err := ListTasks("")
	if err == nil || !strings.Contains(err.Error(), "run gain config set workspacePath <path>") {
		t.Fatalf("ListTasks() error = %v, want actionable missing setting", err)
	}
}

func TestListTasksUsesPersistedWorkspaceAndIgnoresEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("WORKSPACE_PATH", "")

	persistedWorkspace := evalPath(t, filepath.Join(t.TempDir(), "persisted"))
	makeRepository(t, persistedWorkspace, false)
	persistedTask := makeTask(t, persistedWorkspace, "persisted")
	if err := config.Set("workspacePath", persistedWorkspace); err != nil {
		t.Fatalf("set persisted workspace: %v", err)
	}

	got, err := ListTasks("")
	if err != nil {
		t.Fatalf("ListTasks() with persisted workspace: %v", err)
	}
	assertPaths(t, got, persistedTask)

	environmentWorkspace := evalPath(t, filepath.Join(t.TempDir(), "environment"))
	makeRepository(t, environmentWorkspace, false)
	makeTask(t, environmentWorkspace, "environment")
	t.Setenv("WORKSPACE_PATH", environmentWorkspace)

	got, err = ListTasks("")
	if err == nil || !strings.Contains(err.Error(), "run gain config set workspacePath <path>") {
		t.Fatalf("ListTasks() with environment workspace error = %v, want configured workspace selection", err)
	}
	assertPaths(t, got, persistedTask)
}

func TestListTasksDiscoversRepositoriesAndFiltersTasks(t *testing.T) {
	workspace := evalPath(t, t.TempDir())
	project := filepath.Join(workspace, "project")
	makeRepository(t, project, true) // A .git file identifies linked worktrees too.

	valid := []string{
		makeTask(t, project, "ordinary"),
		makeTask(t, project, ".hidden-task"),
		makeTask(t, project, "empty"),
	}
	for _, name := range []string{"main", "trash", "ignore"} {
		makeTask(t, project, name)
	}
	if err := os.WriteFile(filepath.Join(project, ".work", "not-a-task"), []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A nested repository is not independently discovered below a repository root.
	nested := filepath.Join(project, "nested-repository")
	makeRepository(t, nested, false)
	makeTask(t, nested, "not-discovered")

	hiddenRepository := evalPath(t, filepath.Join(workspace, ".hidden", "repository"))
	makeRepository(t, hiddenRepository, false)
	valid = append(valid, makeTask(t, hiddenRepository, "hidden-repo-task"))

	// Directories in the discovery exclusion set must not be traversed.
	exclusionsParent := filepath.Join(workspace, "exclusions")
	if err := os.MkdirAll(exclusionsParent, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, excluded := range []string{".work", "ignore", "node_modules"} {
		excludedDir := filepath.Join(exclusionsParent, excluded, "nested")
		if err := os.MkdirAll(filepath.Join(excludedDir, ".work", "excluded-task"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	assertSamePaths(t, got, valid)
}

func TestListTasksDoesNotFollowSymlinkedWorkOrTasks(t *testing.T) {
	workspace := evalPath(t, t.TempDir())
	external := evalPath(t, t.TempDir())
	externalWork := filepath.Join(external, "external-work")
	makeTask(t, externalWork, "outside")

	repository := filepath.Join(workspace, "linked-work")
	makeRepository(t, repository, false)
	if err := os.Symlink(externalWork, filepath.Join(repository, ".work")); err != nil {
		t.Skipf("directory symlinks are unavailable: %v", err)
	}

	normalRepository := filepath.Join(workspace, "normal")
	makeRepository(t, normalRepository, false)
	work := filepath.Join(normalRepository, ".work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	taskTarget := evalPath(t, t.TempDir())
	if err := os.MkdirAll(taskTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(taskTarget, filepath.Join(work, "linked-task")); err != nil {
		t.Skipf("directory symlinks are unavailable: %v", err)
	}
	wantTask := makeTask(t, normalRepository, "ordinary")

	got, err := ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	assertPaths(t, got, wantTask)
}

func TestListTasksRanksWholeSecondActivityAndDirectoryFallback(t *testing.T) {
	workspace := evalPath(t, t.TempDir())
	repository := filepath.Join(workspace, "repo")
	makeRepository(t, repository, false)
	work := filepath.Join(repository, ".work")

	alpha := makeTask(t, repository, "alpha")
	beta := makeTask(t, repository, "beta")
	hidden := makeTask(t, repository, ".hidden")
	newest := makeTask(t, repository, "zeta")
	ignored := makeTask(t, repository, "ignored")
	fallback := makeTask(t, repository, "fallback")
	symlinksOnly := makeTask(t, repository, "symlinks-only")

	setFileTime(t, filepath.Join(alpha, "nested", ".hidden-file"), time.Unix(1_700_000_000, 900_000_000))
	setFileTime(t, filepath.Join(beta, "activity"), time.Unix(1_700_000_000, 100_000_000))
	setFileTime(t, filepath.Join(hidden, "activity"), time.Unix(1_700_000_000, 500_000_000))
	setFileTime(t, filepath.Join(newest, "activity"), time.Unix(1_700_000_001, 1))
	setFileTime(t, filepath.Join(ignored, "activity"), time.Unix(1_700_000_000, 0))
	setFileTime(t, filepath.Join(ignored, "ignore", "newer"), time.Unix(1_800_000_000, 0))
	setFileTime(t, filepath.Join(ignored, "nested", "ignore"), time.Unix(1_800_000_001, 0))

	// Empty tasks and tasks containing only symlinks fall back to their own mtime.
	for _, task := range []string{fallback, symlinksOnly} {
		if err := os.Chtimes(task, time.Unix(1_600_000_000, 0), time.Unix(1_600_000_000, 0)); err != nil {
			t.Fatal(err)
		}
	}
	outsideFile := filepath.Join(evalPath(t, t.TempDir()), "outside")
	if err := os.WriteFile(outsideFile, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(outsideFile, time.Unix(1_900_000_000, 0), time.Unix(1_900_000_000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(symlinksOnly, "linked-file")); err != nil {
		t.Skipf("file symlinks are unavailable: %v", err)
	}
	if err := os.Symlink(evalPath(t, t.TempDir()), filepath.Join(symlinksOnly, "linked-directory")); err != nil {
		t.Skipf("directory symlinks are unavailable: %v", err)
	}
	if err := os.Chtimes(symlinksOnly, time.Unix(1_600_000_000, 0), time.Unix(1_600_000_000, 0)); err != nil {
		t.Fatal(err)
	}

	got, err := ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	assertPaths(t, got,
		filepath.Join(work, "zeta"),
		filepath.Join(work, ".hidden"),
		filepath.Join(work, "alpha"),
		filepath.Join(work, "beta"),
		filepath.Join(work, "ignored"),
		filepath.Join(work, "fallback"),
		filepath.Join(work, "symlinks-only"),
	)
}

func TestListTasksHandlesAbsentAndNonDirectoryWorkFolders(t *testing.T) {
	workspace := t.TempDir()
	makeRepository(t, workspace, false)
	got, err := ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no tasks, got %v", got)
	}

	if err := os.WriteFile(filepath.Join(workspace, ".work"), []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = ListTasks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no tasks for non-directory .work, got %v", got)
	}
}

func TestListTasksRejectsInvalidWorkspace(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := ListTasks(missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("expected contextual error for missing root %q, got %v", missing, err)
	}

	file := filepath.Join(t.TempDir(), "workspace-file")
	if err := os.WriteFile(file, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ListTasks(file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("expected non-directory error for %q, got %v", file, err)
	}
}

func makeRepository(t *testing.T, path string, gitFile bool) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	git := filepath.Join(path, ".git")
	if gitFile {
		if err := os.WriteFile(git, []byte("gitdir: ../.git/worktrees/example\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(git, 0o755); err != nil {
		t.Fatal(err)
	}
}

func makeTask(t *testing.T, repository, name string) string {
	t.Helper()
	path := filepath.Join(repository, ".work", name)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return evalPath(t, path)
}

func setFileTime(t *testing.T, path string, modified time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("activity"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func assertPaths(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paths mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func assertSamePaths(t *testing.T, got, want []string) {
	t.Helper()
	gotCopy := append([]string(nil), got...)
	wantCopy := append([]string(nil), want...)
	sort.Strings(gotCopy)
	sort.Strings(wantCopy)
	assertPaths(t, gotCopy, wantCopy...)
}
