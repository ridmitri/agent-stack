# Manual CLI testing guidance

Use this contract for repeatable Bash scripts that test CLI programs against isolated fixtures. API scripts should also follow `testing_api.md`.

## Scope and inputs

Create a runnable script only when the task requests manual test preparation. Read the task specification, plan, final implementation, available check and cleanup evidence, and current command behavior. Derive expectations from current source and requirements; verify historical assertions before reuse.

Scripts prepare fixtures and report observations, without changing product source or workflow metadata or claiming a person ran the tests. Keep durable notes, scripts, and evidence in the task artifacts. Store disposable builds, homes, logs, and fixtures under `.agents/artifacts/` under the session workspace or an explicitly configured task artifact directory, outside the task artifacts.

## Isolation and setup

- Require an explicitly selected executable or provide a portable, task-appropriate default. Allow an override such as `CLI_BIN`, verify it is executable, and print its path in the run summary. Do not silently select a similarly named command from `PATH`.
- Check prerequisites before creating fixtures. Report partial setup failures and let guarded cleanup remove only the root created by the run.
- Give each case its own home, files, and output captures so cases can run independently. Use command-scoped environment assignments where possible.
- If the application stores user settings, use its supported home/config override with a fresh per-case directory. Confirm in source that the override controls the relevant location. If configuration cannot be isolated safely, stop and explain the prerequisite.
- Quote path and argument expansions. Include a fixture path containing spaces to exercise quoting.

## Cases and reporting

Use one function per behavior. Each case controls its inputs, runs the selected executable, and asserts the applicable exit status, stdout, and stderr. Capture output in files under the case directory to preserve spaces and newlines.

Explicitly capture expected failures, for example with `if`, so `set -e` does not terminate the suite before assertions. For success, verify status zero and documented output; for failure, verify nonzero status and the expected diagnostic. On unexpected results, print the case name, command context, status, and relevant output paths or contents to stderr.

Run all independent cases, count failures, and return nonzero if any fail. Support selecting a single case with the same setup and assertions as a full run. Print the fixture root at the beginning and pass/fail counts at the end.

## Cleanup and reruns

Create a unique fixture root with `mktemp -d` below the configured artifact directory and immediately write a suite-specific ownership marker. Install cleanup for normal exit and interruption. Before recursive deletion, verify:

1. The root is nonempty and is neither `/` nor the artifact directory itself.
2. The root is in the expected artifact location and contains the marker written by this run.
3. The marker contents identify this suite, not merely a generic filename.

If a guard fails, report the path and leave it untouched. Never delete a guessed temporary directory or user-supplied path. `KEEP_TEST_FIXTURES=1` must retain the marked root and print its path without changing reporting or test status.

Each rerun creates a fresh root unless the user explicitly selects retained fixtures for inspection. Provide read-only commands to inspect retained data; later cleanup must pass the same ownership checks. Handle `INT` and `TERM` through guarded cleanup. Use Bash 3.2 features available on macOS; do not use `mapfile`.

## Suite pattern

This schematic is not copy-ready. Implement the helpers and case commands and assertions.

```bash
#!/usr/bin/env bash
set -u

CLI_BIN="${CLI_BIN:?select the executable}"
TEST_ROOT="$(create_marked_suite_root)" || exit 2

cleanup() {
  # Retain on request; otherwise delete only after root and owner-marker checks.
  :
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

failures=0
passed=0

run_test() {
  local name="$1"
  # A separate process preserves errexit while the parent checks its status.
  (set -e; "$name") &
  local test_pid=$!
  if wait "$test_pid"; then
    printf 'PASS %s\n' "$name"
    passed=$((passed + 1))
  else
    printf 'FAIL %s\n' "$name" >&2
    failures=$((failures + 1))
  fi
}

expect_failure() {
  local expected="$1"
  local case_dir="$2"
  shift 2
  if "$@" >"$case_dir/stdout" 2>"$case_dir/stderr"; then
    return 1
  fi
  [ ! -s "$case_dir/stdout" ] && grep -Fq "$expected" "$case_dir/stderr"
}

test_success() {
  # Use isolated fixtures; assert successful command status and output.
  :
}

test_expected_failure() {
  # Set up a case directory, then call:
  # expect_failure "expected diagnostic" "$case_dir" "$CLI_BIN" invalid-argument
  :
}

run_selected_cases "${1:-all}" \
  test_success \
  test_expected_failure
```

Implement `create_marked_suite_root` and `run_selected_cases` to provide the setup and selection above. The latter calls `run_test` for each selected case, prints pass/fail counts, and returns nonzero if any case fails. Adapt `expect_failure` when stdout is expected or diagnostics need different assertions; report unexpected status and output locations. Point `ARTIFACT_BASE` below the workspace artifact directory, validate the executable during preflight, and mark the unique directory before running cases.
