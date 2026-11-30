# Create a task workspace

Create the initial metadata as the first task action after reading applicable
repository instructions and resolving the project. Setup is local and does not
start the workflow.

## Resolve the bundle and workspace

The host must resolve each task-manager reference input to a file in the loaded
`task-manager` bundle. For shell examples, set `TASK_MANAGER_ROOT` to the absolute
path of that loaded bundle directory (the directory containing `SKILL.md`); do
not assume a source checkout or installation location. Resolve bundled templates
and scripts relative to their own files.

Set `WORKSPACE_PATH` to an existing workspace directory containing the target
project. This value is required; there is no default workspace. The project may
be supplied relative to `WORKSPACE_PATH` or as an absolute path inside it.

## Initialize

Use the project supplied by the user, or the current repository when unambiguous.
Ask only if the project or task title cannot be determined. Do not check Git
status, pull, create branches, load a companion source-control skill, or wait for
a clean repository. Source control is a separate operation governed by
repository instructions.

Run the local initializer once:

```bash
python3 "$TASK_MANAGER_ROOT/scripts/task_init.py" --app-dir "<PROJECT_PATH>" --name "<TASK_NAME_OR_TITLE>"
```

- `--app-dir`: project path relative to `WORKSPACE_PATH`, or its absolute path.
  Omit only when running inside the target repository.
- `--name`: preserve an exact prefixed name such as `ABC-123_add_map_view` or
  `033_filter_map`. Otherwise the script uses the first three title words and
  the next three-digit number from shallow `.work/` and `.work/main/` directory
  scans. It reuses an active task with that slug. Do not research names, scan
  history, fetch Jira titles, or request approval for routine naming.
  New names must include a descriptive slug; a numeric prefix or issue key alone
  is insufficient. Derive the title from the supplied prompt when possible.
  For an issue-key-only request that needs its Jira title, use the Jira setup
  reference; otherwise ask for the missing task title. Preserve existing paths.
- `--description`: requirements from the supplied prompt, passed with safe shell
  quoting. Use the prompt directly; the workflow's spec step can refine it later.
  Omit for a project-and-name-only request.
- `--description-file`: path to an existing file with long imported text. The
  script reads it after metadata is written. Use this for imported body text
  instead of passing a long `--description` argument. Keep temporary imports in
  a task-owned temporary location and remove only the temporary file you created
  after setup completes.
- `--jira`: optional full Jira browse URL recorded unchanged as `task.jira`.
  Omit to leave `jira: null`. Do not pass a bare issue key; the Jira setup
  reference can provide a URL only when one was supplied or configured.
- `--domain`: optional nonempty domain string. Examples include
  `frontend`, `backend`, and `developer-tooling`; these are non-exhaustive.
  No automatic legacy-value mapping or repository-name inference is used.
  Omission leaves `task.domain: null` for later classification from task context;
  explicitly blank input is rejected. No plans checkout or service is required.

Example: `--app-dir sample-app --name "speed up new task"` creates the next
numbered `speed_up_new` task without any source-control calls.

## Creation contract

The script creates `.work/<task-name>/.meta.<task-name>.yml` first, from the
skill's bundled `.meta.template.yml`, closes it, and prints a flushed `META_READY`
line with its absolute path, created/preserved status, and elapsed milliseconds.
Then it creates `.work/<task-name>/spec.md` with the task title and paths, plus
`## Description` only when supplied. Remote image references stay in the prompt;
when no usable URL exists, supply an image description. Do not download images.

Only those two output files are created by the initializer. Existing files are
preserved on rerun. The metadata contains resolved project, task, planned branch
name, explicit domain or null, the caller-supplied full Jira URL or null, and
absolute paths for `activeTaskDirectory`, `activeTaskMetadata`, and
`agentWorkingDirectory`; `branchName` does not claim a branch exists.
`worktreeName` starts as `null`; setup does not create or infer a worktree. When
a worktree is assigned, the orchestrator records its actual manager identity and
working directory. Successful ejection removes `worktreeName` while retaining
`branchName`. Metadata write errors fail setup, rather than producing a success
warning. The helper refuses missing or invalid `WORKSPACE_PATH`, projects outside
that workspace, and unsafe task output locations before writing.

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
