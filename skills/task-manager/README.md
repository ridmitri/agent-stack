# Task manager skill maintenance

The orchestrator composes and runs task workflows. Workers complete the
assignment in their record inputs. Keep each prompt focused on its task.

## Files

- `SKILL.md` selects the task-manager references.
- `references/orchestrator.md` defines how to run workflows. Its frontmatter
  starts with `task` and `workflow` for the initializer, followed by
  `workflow_templates` for composing workflows.
- Files in `references/` define task setup or one kind of assigned work.
- `scripts/` contains the local initializer and supporting tools.

## Workflow guidance

Treat the examples as patterns. Compose only the steps useful for the request,
keep records in one ordered list, and give each record an ID, inputs, outputs,
and status. A plan may inspect the code directly without a separate research
step. Use an implementation loop (`kind: loop`) for checklist implementation, including a grouped single first-order item with nested children.

Preserve completed work, active attempts, and human decisions when resuming.
Recover clear failures using saved evidence, and stop with the specific action
needed when a decision or missing prerequisite prevents progress. Each dispatched
assignment gets its own detailed commit describing what changed and why.

For a task title, the initializer allocates the next number for the repository's
`Ticker` in its root `AGENTS.md`. Numbering includes active and archived tasks
with that ticker. Supply an exact ticker-prefixed task name to bypass allocation.
Task initialization can store a ticket or issue URL in `task.ticket`.

## Bundle and runtime

Resolve skill references and script paths inside the loaded bundle, regardless
of the current directory. Invoke bundled scripts by their resolved paths. The
initializer treats the current directory as the workspace and creates only task
metadata and the initial spec. Host tools, repositories, credentials, services, and
project dependencies are runtime inputs. Report an unavailable prerequisite
when an operation needs it.

## Updating the skill

Change the file that owns the behavior, update references and examples affected
by its contract, then review the resulting source changes. Keep this maintenance
guide concise and put execution instructions in their task reference.
