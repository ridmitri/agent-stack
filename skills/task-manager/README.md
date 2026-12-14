# Task manager skill maintenance

The orchestrator composes and runs task workflows. Workers complete the
assignment in their record inputs. Keep each prompt focused on its task.

## Files

- `SKILL.md` selects the task-manager references.
- `references/orchestrator.md` owns workflow design, dispatch, recovery, state,
  and optional workflow patterns.
- `references/.meta.template.yml` defines task metadata and a starter workflow.
- Files in `references/` define task setup or one kind of assigned work.
- `scripts/` contains the local initializer and supporting tools.

## Workflow guidance

Treat the examples as patterns. Compose only the steps useful for the request,
keep records in one ordered list, and give each record an ID, inputs, outputs,
and status. A plan may inspect the code directly without a separate research
step. Use an implementation loop when the plan has multiple ordered tasks.

Preserve completed work, active attempts, and human decisions when resuming.
Recover clear failures using saved evidence, and stop with the specific action
needed when a decision or missing prerequisite prevents progress. Each completed
implementation item gets its own detailed commit describing what changed and why.

Task names use the target repository's `Ticker` from its root `AGENTS.md` when
available. Numbering includes archived and legacy task folders. Without a ticker,
the initializer uses the existing numeric prefix format. Task initialization
records an optional full Jira browse URL in metadata. It does not import Jira
issues.

## Bundle and runtime

Resolve skill references inside the loaded bundle, regardless of the current
directory. Shell examples use `TASK_MANAGER_ROOT` for that bundle. The
initializer requires an existing `WORKSPACE_PATH` and creates only task metadata
and the initial spec. Host tools, repositories, credentials, services, and
project dependencies are runtime inputs. Report an unavailable prerequisite
when an operation needs it.

## Updating the skill

Change the file that owns the behavior, update references and examples affected
by its contract, then review the resulting source changes. Keep this maintenance
guide concise and put execution instructions in their task reference.
