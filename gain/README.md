# gain

`gain` is a small, standalone Cobra CLI. `eq` lists active workspace tasks by
recent activity, `frontmatter` extracts generic YAML frontmatter from a
Markdown file and prints it as JSON, and `config` stores global Gain variables.

## Build

Build the local binary at `bin/gain`:

```sh
make build
```

Build the supported Linux, macOS, and Windows binaries under `bin/<os>/<arch>/`:

```sh
make binaries
```

The module requires Go 1.27.3 or newer. Run the complete local validation suite
with:

```sh
make check
```

`make check` validates formatting, runs Staticcheck, `go vet`, tests, and the Go
modernization check (`go fix -diff`). It reports findings and exits unsuccessfully
when a check fails. It does not rewrite source files, update application
dependencies, install executables, or rebuild `bin/gain`. The first lint run may
download the pinned Staticcheck v0.8.2 tool into the Go module cache.

Run an individual check with `make fmt-check`, `make lint`, `make vet`,
`make test`, or `make modernize-check`. `golint` is deprecated and frozen; Gain
uses the maintained Staticcheck tool alongside `go vet` instead. See the
[golint project notice](https://golang.org/x/lint) and
[Staticcheck documentation](https://staticcheck.dev/docs/).

Formatting and modernization fixes are deliberate source edits. To review
formatting changes, run `gofmt -d` on the files reported by `make fmt-check`;
apply them with `gofmt -w` only after reviewing the diff. To preview
modernization changes, run `go fix -diff ./...`; to apply them, run `go fix
./...` and review the resulting source diff. Rerun `make check` after applying
either kind of fix. `make` continues to run the local build, tests, and vet.
These targets use the Go toolchain and do not install `gain` or update
application dependencies.

To build the scratch-container image, first run `make binaries`, then build for
a supported Linux architecture, for example:

```sh
docker build --platform linux/amd64 -t gain .
```

The Docker image runs the matching `bin/linux/<arch>/gain` binary as `/gain`.

## Run

Run the built binary directly:

```sh
bin/gain --help
bin/gain eq
bin/gain eq /path/to/workspace
bin/gain frontmatter path/to/document.md
bin/gain config set workspacePath /path/to/workspace
bin/gain config get workspacePath
bin/gain config set gitWorktreesPath /Users/example/work/.worktrees
bin/gain config get gitWorktreesPath
```

### `config set KEY VALUE` and `config get KEY`

Gain application settings are stored as a JSON object in
`~/.config/gain/config.json`. The typed schema currently declares
`workspacePath` as a `string`. Commands take settings from explicit parameters
or this file; global Unix environment variables are not setting sources.
`config set` writes or replaces the value and is quiet on success. `config get`
prints the persisted value followed by a newline.

```sh
bin/gain config set workspacePath /Users/example/work
bin/gain config get workspacePath
bin/gain config set gitWorktreesPath /Users/example/work/.worktrees
bin/gain config get gitWorktreesPath
```

The supported string settings are `workspacePath` and `gitWorktreesPath`.
Both are persisted in the JSON file and can be set independently.
The former `WORKSPACE_PATH` JSON key is unsupported and must be replaced with
`workspacePath` before the file can be loaded.

Every present setting must be a nonempty JSON string. Empty or whitespace-only
strings, `null`, wrong JSON types, unknown settings, malformed files, and
filesystem failures are reported with config context; invalid configuration is
not replaced. A missing required setting produces an actionable error such as
`run gain config set workspacePath <path>`.

### `eq [workspace-root]`

`eq` lists active task directories across a workspace, newest activity first.
An explicit workspace root takes precedence. Without one, `eq` requires the
persisted `workspacePath` setting. It does not consult the `WORKSPACE_PATH`
process environment variable or default to `~/work`. The selected root must be
an accessible directory and is resolved to its physical absolute path, so
paths printed for a workspace chosen through a symlink use the physical path.

For each active task, `eq` prints the expected metadata-file path
`.meta.<task-name>.yml` inside the task directory, one absolute path per line.
This is the only output form: metadata paths are printed by default, even when
the metadata file does not exist, and `--meta` is not supported. An empty result
writes nothing to standard output and succeeds. The command reads the workspace
without changing its contents and does not require Python or `uv`.

Discovery searches workspace directories, including hidden directories, and
stops descending at each repository root (a directory containing a `.git`
file or directory). This includes linked worktrees identified by a `.git` file.
Within each repository, only immediate real directories under its real `.work`
directory are considered tasks; `main`, `trash`, and `ignore` are excluded.
Repository discovery skips directories named `.git`, `.work`, `ignore`, and
`node_modules`, and does not follow directory symlinks. Symlinked `.work`
directories and task directories are ignored. A task may be hidden or empty.

Tasks are ordered by the newest modification time of any regular file beneath
them, including files in nested or hidden directories. Entries named `ignore`
and everything beneath them are omitted from activity ranking, as are symlinks.
Times are compared at whole-second precision; equal times are ordered by
ascending absolute task path using bytewise ordering. If a task has no eligible
regular files, its directory modification time determines its position.

An invalid or inaccessible workspace and filesystem inspection failures are
reported on standard error and exit unsuccessfully. When `eq` needs
`workspacePath`, malformed config fails before any task paths are printed; an
explicit argument bypasses config loading. Missing configuration reports the
`gain config set workspacePath <path>` command.
More than one positional argument prints usage to standard error and exits with
status 2; other command failures use status 1. This native Gain command does
not install or replace any existing shell function or wrapper.

### `frontmatter <markdown-file>`

`frontmatter` reads one Markdown file and writes one newline-terminated JSON
object to standard output. It never changes the input file. The top-level YAML
value must be a mapping with string keys. Nested mappings, arrays, strings,
booleans, numbers, and null values are supported when they are JSON-compatible.
YAML dates and timestamps are returned as strings.
For example, given `article.md`:

```markdown
---
title: Example
published: true
author:
  name: Ada
  links:
    - https://example.test/ada
tags: [notes, demo]
---

The Markdown body is ignored, including any later `---` lines.
```

Run:

```sh
bin/gain frontmatter article.md
```

Output:

```json
{"author":{"links":["https://example.test/ada"],"name":"Ada"},"published":true,"tags":["notes","demo"],"title":"Example"}
```

The opening `---` must be the first line (an optional UTF-8 BOM is accepted).
Standalone `---` lines delimit the block; LF and CRLF line endings are
accepted, and the closing delimiter may be the final line at EOF. Only the
frontmatter block is parsed; the Markdown body is ignored. Files without
frontmatter and empty frontmatter both produce `{}`. An opened block without a
closing delimiter, malformed YAML, a non-mapping top-level value, non-string
mapping keys, and YAML values that cannot be represented as JSON produce an
error and a nonzero exit status. Read and output errors also fail the command;
diagnostics are written to standard error. Exactly one file path is required.

`gain` is built from this local module; it is not installed by these build
instructions and does not perform automatic updates or require service
credentials.
