# Initialize a task from Jira

Use Jira only when the user supplies an issue key or browse URL. Preserve a
readable task name: an issue key by itself is not a descriptive task name. Jira
access is optional and requires an explicitly supplied HTTPS site URL or
`JIRA_BASE_URL`; this skill has no tenant default.

Fetch the issue and create the local workspace as two separate operations. Do
not use a combined setup CLI, retry in a loop, or claim an import when it failed.

## Choose the path

- **Local-only** (descriptive title known, no Jira import requested): skip fetch.
  Run the boilerplate command and pass `--jira` only if a full browse URL was
  supplied.
- **Import requested**: fetch first, then run boilerplate. For a key-only request,
  set `JIRA_BASE_URL` to the user's HTTPS Jira site. A supplied browse URL can
  establish the site and context path; if `JIRA_BASE_URL` is also set it must
  match. On fetch failure, if a descriptive title is already known, still create
  local metadata and spec with no imported description; otherwise create
  nothing. Do not create a key-only task folder.

## 1. Fetch

Resolve `TASK_MANAGER_ROOT` to the absolute root of the loaded skill bundle (the
directory containing `SKILL.md`). Do not assume where source or installed copies
are located. `JIRA_AUTHORIZATION` is optional and must contain the complete
single HTTP Authorization header value; set it in the process environment, never
in a command argument or log. The client uses HTTPS with normal certificate
validation, a bounded timeout, no retries, an 8 MiB response limit, and rejects
cross-origin redirects when authenticated. No credential wizard or external
helper executable is required.

```bash
python3 "$TASK_MANAGER_ROOT/scripts/task_jira_fetch.py" "<KEY_OR_BROWSE_URL>"
```

A key-only request requires configuration, for example:

```bash
JIRA_BASE_URL="https://jira.example.org" \
  python3 "$TASK_MANAGER_ROOT/scripts/task_jira_fetch.py" "ABC-123"
```

For an offline import, save user-provided Jira-shaped or normalized issue JSON
to a task-owned temporary file and use the normalized shape
`{"key":"ABC-123","summary":"Descriptive title","description":"Optional text","url":"https://jira.example.org/browse/ABC-123"}`:

```bash
python3 "$TASK_MANAGER_ROOT/scripts/task_jira_fetch.py" --input-json "<ISSUE_JSON_FILE>"
```

Offline JSON must contain a key, descriptive summary and full browse URL; it
requires no network or authentication. The script prints one JSON object to
stdout with `key`, `summary`, `description`, `url`, and `suggested_name`. It writes
no task files. Jira Cloud rich-text descriptions are converted to plain text;
malformed/unsupported fields, missing configuration and transport errors fail
with a concise message that does not print authorization values. Optional
`--timeout` defaults to 30 seconds and must be in `(0, 120]`.

Use the returned `url` unchanged when creating task metadata. The suggested name
is `{key}_{slug(summary)}`, using the first three `[a-z0-9]+` words of the
summary. If offline JSON includes an explicit browse URL it is retained; key-only
network requests use the configured or supplied Jira site to form the URL.

If fetch fails, do not retry automatically. Continue only when a descriptive
title is already known, without an imported description. A missing or
unreachable optional Jira service blocks the requested import, not local task
setup with a known title.

## 2. Choose the task name

Look under the target project's `.work/` for directories named `<KEY>` or
`<KEY>_*`:

- Exactly one match: use that folder name and ignore `suggested_name`.
- Several matches: stop and ask; do not create another folder.
- None: use `suggested_name` from fetch. If the user already supplied a
  descriptive title, use `{KEY}_{slug(title)}` instead, with the same three-word
  `[a-z0-9]+` slug rule, unless an existing unique folder matched above.

A numeric prefix or Jira key alone is not a descriptive title.

## 3. Boilerplate

Keep imported description text in a temporary file in the intended task folder;
create the folder only as needed and use a unique temporary filename. Run the
initializer with that file so metadata is written before the description is read.
Delete only the temporary file you created after successful or failed setup; do
not remove other task files. Resolve `WORKSPACE_PATH` to the existing workspace
and `TASK_MANAGER_ROOT` as described above.

```bash
WORKSPACE_PATH="<WORKSPACE_ROOT>" \
  python3 "$TASK_MANAGER_ROOT/scripts/task_init.py" --app-dir "<PROJECT_PATH>" \
  --name "<NAME>" --description-file "<TEMP_DESC>" --jira "<URL>"
```

Omit `--description-file` when there is no imported description (local-only, or
fetch failed with a known title). `--jira` must be the full browse URL, never a
bare key; if the URL was not supplied or successfully resolved, leave it null.

Existing files are preserved on rerun (`task_init` uses exclusive creation). Do
not overwrite an edited spec.

## Report

Keep a short status summary (workspace created; workflow not started). Report
whether fetch ran and succeeded, then whether local workspace files were created
or preserved. Then print each created file's absolute path as plain text: the
metadata path on its own line, then the spec path on its own line. Quote the
`META_READY` and `SPEC_READY` absolute paths from `task_init.py` plainly; those
script lines remain machine proof. Do not use Markdown links, `file://` links, or
labeled clickable links. Do not wrap a path in `[]()`. Do not emit labeled links
such as `Task metadata` or `Task specification`. Do not claim a Jira description
was imported when fetch failed or was skipped. Do not start the workflow.
