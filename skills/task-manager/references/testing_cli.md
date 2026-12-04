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

This schematic shows the suite flow; it is not a copy-ready script. Keep the
implementation-specific commands and assertions inside the case functions. A
Gain suite can use one case for the `workspacePath` set/get round trip and
another that expects a config containing the former `WORKSPACE_PATH` key to be
rejected. Give each case its own home so Gain's
`~/.config/gain/config.json` stays isolated.

```bash
#!/usr/bin/env bash
set -u

CLI_BIN="${CLI_BIN:?select the Gain executable}"
TEST_ROOT="$(create_marked_suite_root)" || exit 2

cleanup() {
  # Retain on request; otherwise delete only after root and owner-marker checks.
  :
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

test_config_round_trip() {
  # Use an isolated home; assert successful command status and output.
  :
}

test_reject_former_key() {
  # Seed an isolated home with the former key; assert failure and its diagnostic.
  :
}

run_selected_cases "${1:-all}" \
  test_config_round_trip \
  test_reject_former_key
```

`create_marked_suite_root` and `run_selected_cases` stand for the shared setup, case runner, and reporting pattern described above:
prepare one owned root, install cleanup, run every case or one selected case,
aggregate failures, and return a nonzero suite status when any case fails.
Concrete scripts must implement those helpers, capture status and outputs, and
quote all paths. `ARTIFACT_BASE` should point below the workspace artifact
directory; validate the executable during preflight and mark the unique
directory before test cases run.

Current Gain behavior persists `workspacePath` and rejects unknown JSON fields,
including `WORKSPACE_PATH`. A historical test that expected migration from that
key records past behavior; keep it as evidence, not as the present expectation.
If behavior changes, revise the example after checking the current implementation
and requirements.
