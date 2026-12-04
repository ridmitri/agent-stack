# Manual CLI testing guidance

Use this reference for repeatable Bash test scripts that run a command-line
program against isolated fixtures. It defines the shared setup, case, reporting,
and cleanup conventions. API scripts should use this contract for their shell
runner and add the request-specific guidance from `testing_api.md`.

## Scope and inputs

Create a runnable test script only when the task requests manual test
preparation. Read the task specification and plan, the final implementation and
available check or cleanup evidence, and the current behavior of the command.
Derive expected results from current source and the task requirements. Historical
scripts and recorded sessions can help identify useful fixtures, but do not treat
their old assertions as current requirements without checking them.

The script prepares fixtures and reports observations; it does not change
product source, workflow metadata, or claim that a person ran the tests. Keep
durable test notes, scripts, and evidence in the task artifacts. Put disposable
build outputs, temporary homes, logs, and fixture data under
`$WORKSPACE_PATH/.agents/artifacts/` (or an explicitly configured task artifact
directory), not in the task artifact directory.

## Isolate the program and fixtures

- Require the executable to be selected explicitly or provide a portable,
  task-appropriate default. Allow an override such as `CLI_BIN`; check that the
  selected path is executable and print it in the run summary. Do not silently
  use whichever similarly named command happens to be on `PATH`.
- Keep setup under the suite's fixture root. If the application stores user
  settings, point its supported home/config override at a fresh per-case
  directory. Confirm from source that the override controls the relevant config
  location. If configuration cannot be isolated safely, stop and explain the
  prerequisite rather than using or altering a real user configuration.
- Give each case its own home, files, and output captures so cases can run in any
  order and a failed case does not contaminate the next one. Use command-scoped
  environment assignments where possible.
- Quote every variable expansion that represents a path or argument. Include a
  fixture path containing spaces in examples or test data so quoting is
  exercised.
- Check prerequisites before creating fixtures. If setup fails partway through,
  report the failed step and let guarded cleanup handle only the root created by
  this run.

## Run independent cases and capture results

Use one function per behavior, with a clear expected result. A case should
control its inputs, run the selected executable, and assert its own exit status,
stdout, and stderr as applicable. Capture output in files under that case's
directory; this preserves spaces and newlines and makes a failure easy to
inspect. Do not infer success from a command merely running.

When a command is expected to fail, capture its status using an `if` statement
or equivalent explicit handling. Under `set -e`, do not let an expected failure
terminate the entire suite before its error output can be checked. For a
successful command, verify status zero and the documented output. For a failing
command, verify nonzero status and the specific diagnostic that demonstrates the
expected failure. On an unexpected result, print the case name, command context,
status, and relevant stdout/stderr paths or contents to stderr.

Run all independent cases even when one fails, count failures, and return a
nonzero suite status if any case fails. Keep a way to select one case for a
targeted rerun; it must use the same setup and assertions as a full run. Print
the fixture root at the beginning and the final pass/fail count at the end.

## Safe teardown and reruns

Create a unique fixture root with `mktemp -d` below the configured artifact
directory. As soon as it exists, write a suite-specific ownership marker inside
it. Install cleanup for normal exit and interruption. Cleanup must verify all of
the following before recursive deletion:

1. The root variable is nonempty and is not `/` or the artifact directory
   itself.
2. The root is in the expected artifact location and has the ownership marker
   written by this run.
3. The marker contents match this suite, rather than a generic filename alone.

If any guard fails, report the path and leave it untouched. Never run a broad
cleanup such as deleting a guessed temporary directory or a user-supplied path.
Support an explicit `KEEP_TEST_FIXTURES=1` option that retains the marked root
for investigation and prints its path. This option should not disable reporting
or change the test result.

A rerun creates a fresh root unless the user explicitly selects retained
fixtures for inspection. Do not reuse stale setup implicitly. To inspect retained
data, report its path and provide commands that only read or list it; a later
cleanup must still pass the ownership checks. Handle `INT` and `TERM` by exiting
through the same guarded cleanup path. Use Bash features available in the
default macOS Bash 3.2; in particular, do not use `mapfile`.

## Gain configuration example

This example shows the shared structure for a small CLI suite. It uses a fresh
`HOME` for each case, including for Gain's `~/.config/gain/config.json`, and
keeps generated files below the workspace artifact directory. Select the Gain
binary with `CLI_BIN` or the portable default below. The former JSON key
`WORKSPACE_PATH` is currently rejected as an unknown config field; a historical
test that expected migration from that key does not describe current behavior.

```bash
#!/usr/bin/env bash
set -u

CLI_BIN="${CLI_BIN:?Set CLI_BIN to the Gain executable to test}"
ARTIFACT_BASE="${ARTIFACT_BASE:-${WORKSPACE_PATH:?Set WORKSPACE_PATH}/.agents/artifacts}"
KEEP_TEST_FIXTURES="${KEEP_TEST_FIXTURES:-0}"
SUITE_ID='gain-config-cli'

if [ ! -x "$CLI_BIN" ]; then
  printf 'CLI executable is missing or not executable: %s\n' "$CLI_BIN" >&2
  exit 2
fi
mkdir -p "$ARTIFACT_BASE" || exit 2
TEST_ROOT="$(mktemp -d "$ARTIFACT_BASE/gain-config-cli.XXXXXX")" || exit 2
if ! printf '%s\n' "$SUITE_ID" > "$TEST_ROOT/.suite-owner"; then
  # The root is fresh from mktemp; remove it only if it is still empty.
  rmdir "$TEST_ROOT" 2>/dev/null || true
  exit 2
fi
printf 'Using %s\nFixtures: %s\n' "$CLI_BIN" "$TEST_ROOT"

cleanup() {
  local marker="$TEST_ROOT/.suite-owner"
  if [ "$KEEP_TEST_FIXTURES" = 1 ]; then
    printf 'Retained fixtures: %s\n' "$TEST_ROOT"
  elif [ -n "$TEST_ROOT" ] && [ "$TEST_ROOT" != / ] \
      && [ -f "$marker" ] && [ "$(cat "$marker")" = "$SUITE_ID" ]; then
    case "$TEST_ROOT/" in
      "$ARTIFACT_BASE"/*/) rm -rf "$TEST_ROOT" ;;
      *) printf 'Refusing cleanup outside artifact directory: %s\n' "$TEST_ROOT" >&2 ;;
    esac
  else
    printf 'Refusing cleanup; suite ownership check failed for: %s\n' "$TEST_ROOT" >&2
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  return 1
}

run_cli() {
  local expected_status="$1" case_dir="$2"
  shift 2
  local actual_status
  mkdir -p "$case_dir/home" || return 1
  if HOME="$case_dir/home" "$CLI_BIN" "$@" >"$case_dir/stdout" 2>"$case_dir/stderr"; then
    actual_status=0
  else
    actual_status=$?
  fi
  if [ "$actual_status" -ne "$expected_status" ]; then
    printf 'Expected status %s, got %s. stdout=%s stderr=%s\n' \
      "$expected_status" "$actual_status" "$case_dir/stdout" "$case_dir/stderr" >&2
    return 1
  fi
}

test_config_round_trip() {
  local case_dir="$TEST_ROOT/round trip"
  local workspace="$TEST_ROOT/workspace with spaces"
  mkdir -p "$workspace" || return 1
  run_cli 0 "$case_dir" config set workspacePath "$workspace" || return 1
  [ ! -s "$case_dir/stdout" ] || fail 'config set should be quiet' || return 1
  run_cli 0 "$case_dir" config get workspacePath || return 1
  printf '%s\n' "$workspace" > "$case_dir/expected" || return 1
  cmp -s "$case_dir/expected" "$case_dir/stdout" || fail 'config get returned the wrong path' || return 1
  grep -Fq '"workspacePath"' "$case_dir/home/.config/gain/config.json" \
    || fail 'config file does not use workspacePath' || return 1
}

test_reject_former_key() {
  local case_dir="$TEST_ROOT/reject former key"
  mkdir -p "$case_dir/home/.config/gain" || return 1
  printf '{"WORKSPACE_PATH":"%s/value"}\n' "$TEST_ROOT" \
    > "$case_dir/home/.config/gain/config.json" || return 1
  run_cli 1 "$case_dir" config get workspacePath || return 1
  grep -Fq 'WORKSPACE_PATH' "$case_dir/stderr" \
    || fail 'expected the former key to be rejected' || return 1
}

failures=0
requested_case="${1:-all}"
case "$requested_case" in
  all|test_config_round_trip|test_reject_former_key) ;;
  *) printf 'Unknown case: %s\n' "$requested_case" >&2; exit 2 ;;
esac
for test_case in test_config_round_trip test_reject_former_key; do
  if [ "$requested_case" != all ] && [ "$requested_case" != "$test_case" ]; then
    continue
  fi
  if "$test_case"; then
    printf 'PASS %s\n' "$test_case"
  else
    printf 'FAIL %s\n' "$test_case" >&2
    failures=$((failures + 1))
  fi
done

if [ "$failures" -ne 0 ]; then
  printf '%s case(s) failed\n' "$failures" >&2
  exit 1
fi
printf 'PASS: all Gain config CLI checks completed.\n'
```

Run the whole suite with `bash testing.sh`; target one case with
`bash testing.sh test_reject_former_key`. Both forms use the same setup and
assertions.

The example's expected results come from the current Gain config implementation:
`config set workspacePath` persists the string, `config get workspacePath`
prints it with a newline, and `Load` rejects unknown JSON fields. If the command
behavior changes, update the example only after checking the new implementation
and requirements. Preserve old test files and reports as historical evidence;
do not rewrite them to make them appear current.
