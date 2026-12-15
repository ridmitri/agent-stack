# Create a task workspace

Create the initial metadata as the first task action after reading applicable
repository instructions and resolving the project. Setup is local and does not
start the workflow.

## Resolve the bundle and workspace

- Resolve `scripts/task_init.py` relative to the loaded `task-manager` bundle's
  `SKILL.md`. Pass the resolved absolute script path to Python. The initializer
  locates its own template relative to the script.

- Run from the project root or from a directory containing the project. The
  working directory is the workspace boundary.

## Initialize

Use the project supplied by the user, or the current repository when unambiguous.
Ask only if the project or task title cannot be determined. Do not check Git
status, pull, create branches, load a companion source-control skill, or wait for
a clean repository. Source control is a separate operation governed by
repository instructions.

Run the local initializer once:

```bash
python3 "<ABSOLUTE_PATH_TO_TASK_INIT.py>" --app-dir "<PROJECT_PATH>" --name "<TASK_NAME_OR_TITLE>"
```

- `--app-dir`: relative or absolute path at or below the working directory.
  Omit only when running from the target repository root.
- `--name`: preserve an exact prefixed name such as `ASTK-013_add_map_view`,
  `ABC-123_add_map_view`. For a task title, read the `Ticker` from the target
  project's root `AGENTS.md` and combine it with the next three-digit number
  and the first three title words. Scan `.work/` and `.work/main/` for the same
  ticker. Reuse an unambiguous active match. If the project has no ticker,
  require an exact ticker-prefixed name.
  New names must include a descriptive slug; a numeric prefix or issue key alone
  is insufficient. Derive the title from the supplied prompt when possible.
  Preserve existing paths.
- `--description`: requirements from the supplied prompt, passed with safe shell
  quoting. Use the prompt directly; the workflow's spec step can refine it later.
  Omit for a project-and-name-only request.
- `--description-file`: path to an existing file with long imported text. The
  script reads it after metadata is written. Use this for imported body text
  instead of passing a long `--description` argument. Keep temporary imports in
  a task-owned temporary location and remove only the temporary file you created
  after setup completes.
- `--ticket`: full ticket or issue URL recorded as `task.ticket`. Omit to leave
  `ticket: null`.
- `--domain`: optional nonempty domain string. Examples include
  `frontend`, `backend`, and `developer-tooling`; these are non-exhaustive.
  Omission leaves `task.domain: null` for later classification from task context;
  explicitly blank input is rejected. No plans checkout or service is required.

Example: `--app-dir sample-app --name "speed up new task"` creates the next
numbered `speed_up_new` task without any source-control calls.

## Creation contract

The initializer fills in `task` and `workflow` from the frontmatter in
`orchestrator.md`. It creates two files, in this order.

1. `.work/<task-name>/.meta.<task-name>.yml`, with only `spec` and `research`
   in the workflow, both `todo`. It prints `META_READY` after writing the file.
2. `.work/<task-name>/spec.md`, with the title, paths, and any supplied
   description. It prints `SPEC_READY` after writing the file.

The workflow writes `research.md` when the `research` step runs. Keep image
references in the prompt. Describe images that lack a usable URL.

Existing files are preserved on rerun. The metadata contains the resolved
project, task, planned branch, domain or null, supplied ticket URL or null, and
absolute paths for `activeTaskDirectory`, `activeTaskMetadata`, and
`agentWorkingDirectory`; `branchName` does not claim a branch exists.
`worktreeName` starts as `null`; setup does not create or infer a worktree. When
a worktree is assigned, the orchestrator records its actual manager identity and
working directory. Metadata write errors fail setup rather than producing a success
warning. The helper rejects projects outside the working directory and unsafe
task output locations before writing.

Report the `META_READY` path as soon as the command returns. The initializer's
created/preserved results are sufficient proof; do not add directory listings,
verification reads, HTML generation, or workflow dispatch for initialization.
Keep a short status summary (workspace created; workflow not started). Then
print each created file's absolute path as plain text: the metadata path on its
own line, then the spec path on its own line. Quote those `META_READY` and
`SPEC_READY` absolute paths plainly; the script lines remain machine proof. Do
not use Markdown links, `file://` links, or labeled clickable links. Do not wrap
a path in `[]()`. Do not emit labeled links such as `Task metadata` or `Task
specification`. Report partial setup or errors explicitly.
