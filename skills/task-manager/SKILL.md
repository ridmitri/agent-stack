---
name: task-manager
description: Create, adapt, and run task workflows. Use for task setup, workflow design, workflow execution, or task recovery.
allow_implicit_invocation: true
---

# Task manager

The host resolves task-manager reference inputs against this loaded bundle,
regardless of the current directory. Shell examples use `TASK_MANAGER_ROOT` for
this bundle's root, not a fixed source or installation path. Local setup requires
an explicit existing `WORKSPACE_PATH`; projects, task artifacts, tools,
credentials, and services remain caller/host inputs. Optional capabilities must
stop safely when unavailable.

Project is a repository. 
Project has a agentic task tracker in `.work` folder.
Each task has an agentic artifact directory at `.work/<task-id>/`. 
Manage task state in `.work/<task-id>/.meta.<task-id>.yml`. 

## References

### Ochestrator - Task setup and workflow control

- [references/jira.md](references/jira.md): Fetch a Jira issue, then create the local workspace (`task_jira`).
- [references/new.md](references/new.md): Create a blank task workspace (`task_new`).
- [references/.meta.template.yml](references/.meta.template.yml): Workflow schema and template for `.work/<task-id>/.meta.<task-id>.yml`.
- [references/orchestrator.md](references/orchestrator.md): Design or adapt a task-specific workflow, then dispatch it with loop execution, step-state, and human-handover rules.

### Subagents - Workflow steps

- [references/grillme.md](references/grillme.md): Conduct a requested human grilling session and record agreed findings.
- [references/plan_verification.md](references/plan_verification.md): Verify that action items resolve the problem, record technical findings and decisions, and retain the legacy interview contract for saved workflows.
- [references/loop.md](references/loop.md): Implement one checklist task selected and tracked by the orchestrator's `kind: loop` phase.
- [references/checks.md](references/checks.md): Run formatting, static-analysis, build, and test checks appropriate to the changed scope and project conventions.
- [references/cleanup.md](references/cleanup.md): Universal full-stack task cleanup guidance for tests, comments, and dead code.
- [references/worktree_eject.md](references/worktree_eject.md): Push the task branch, verify its GitLab merge request to main, and safely remove its assigned worktree.
- [references/implement.md](references/implement.md): Implement a plan or iteration within scope, with backend API guidance when applicable.
- [references/iterate.md](references/iterate.md): Create the next scoped `iteration_N_spec.md` from a required user prompt and task research.
- [references/plan.md](references/plan.md): Create an implementation plan from task requirements and scoped system research.
- [references/quality_be.md](references/quality_be.md): Assess backend and infrastructure changes for conservative scope, architecture alignment, and code quality.
- [references/quality_fe.md](references/quality_fe.md): Assess frontend changes for architecture alignment, complexity, and code quality.
- [references/research.md](references/research.md): Research the relevant codebase architecture, dependencies, patterns, regressions, and product impact needed for planning.
- [references/spec.md](references/spec.md): Convert a raw prompt and referenced task materials into a specification stored in the task folder.
- [references/testing_cli.md](references/testing_cli.md): Create repeatable Bash CLI test suites with isolated fixtures, clear assertions, and safe cleanup; shared shell setup and test-running guidance.
- [references/testing_api.md](references/testing_api.md): Extend the shared Bash guidance in `testing_cli.md` with source-grounded API contracts, curl helpers, payloads, and response assertions.
- [references/testing_fe.md](references/testing_fe.md): Generate a source-grounded frontend manual verification checklist (`testing.md` or `testing_N.md`) with supplied testing links, not a progress or stats dashboard.
- [references/testing_retrofit.md](references/testing_retrofit.md): Report verified code changes attributable to an explicitly requested interactive manual-testing session, without changing source, evidence, or workflow state.
- [references/ux_checks.md](references/ux_checks.md): Prepare and execute optional interactive frontend UX verification through disposable internal pages and an available browser tool, with explicit component/API contracts and task-local evidence.
