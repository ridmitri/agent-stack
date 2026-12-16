---
name: task-manager
description: Create, adapt, and run task workflows. Use for task setup, workflow design, workflow execution, or task recovery.
allow_implicit_invocation: true
---

# Task manager

The host resolves task-manager references and bundled script paths against this
loaded bundle. Local setup uses the current directory as the workspace.
Projects, task artifacts, tools,
credentials, and services remain caller/host inputs. Optional capabilities must
stop safely when unavailable.

Project is a repository. 
Project has a agentic task tracker in `.work` folder.
Each task has an agentic artifact directory at `.work/<task-id>/`. 
Manage task state in `.work/<task-id>/.meta.<task-id>.yml`. 

## References

### Ochestrator - Task setup and workflow control

- [references/new.md](references/new.md): Create a blank task workspace (`task_new`).
- [references/orchestrator.md](references/orchestrator.md): Run and adapt workflows. The frontmatter contains the starter metadata and workflow patterns.
- [references/operator.md](references/operator.md): Use for interactive operator requests, decisions, handovers, and optional reports. An unattended run uses the orchestrator directly.

### Subagents - Workflow steps

- [references/grillme.md](references/grillme.md): Conduct a requested human grilling session and record agreed findings.
- [references/plan_verification.md](references/plan_verification.md): Review the plan and specification in one assignment, apply corrections, and move work that needs an operator to a task-local follow-up.
- [references/loop.md](references/loop.md): Implement the assigned `kind: loop` unit tracked by the orchestrator: one selected first-order checklist item, or the whole artifact when nested second-order checklists are present.
- [references/checks.md](references/checks.md): Run formatting, static-analysis, build, and test checks appropriate to the changed scope and project conventions.
- [references/cleanup.md](references/cleanup.md): Universal full-stack task cleanup guidance for tests, comments, and dead code.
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
- [references/ux_checks.md](references/ux_checks.md): Prepare and execute optional interactive frontend UX verification through disposable internal pages and an available browser tool, with explicit component/API contracts and task-local evidence.
