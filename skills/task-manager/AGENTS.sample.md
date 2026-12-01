# Task Tracker

A project is one repository under the workspace. A task folder is the path to the agentic specifications and artifacts for one task within that project. Every task folder is located directly under the project root at `.work/<task-name>/`.

```text
<project-root>/
└── .work/
    ├── main/          # completed task artifacts
    └── <task-name>/   # current task specifications and artifacts
```

All `.work/` paths are globally ignored and outside version control. Typical task artifacts include `.work/<task-name>/spec.md`, `.work/<task-name>/plan.md`, and `.work/<task-name>/research.md`.

Each task tracking folder is located at repository-root `.work/<task-id>/`. Resolved tasks are moved to `./main/`.

## Task worktrees

- Create and use a dedicated worktree for each task by default. Perform task source changes in that worktree, not in the main working tree.
- Populate the worktree with Git-tracked files and any additional files specified by `.worktreeinclude`. Do not copy other untracked or ignored files from the main working tree.
- Keep task artifacts in the task tracking folder and record the assigned worktree and working directory in the task metadata so the workflow can find them.

## Workflow Stages

Every task must follow these sequential stages:
1. **research**: Analyze requirements, codebase, and context (`research.md`).
2. **plan**: Outline the implementation steps (`plan.md`).
3. **implement**: Execute the planned changes.

## Requirements

- **Input**: A `spec.md` file must be provided as input inside the task folder (`.work/<task-id>/spec.md`).
- **Reporting**: After each implementation step, a `report.md` file MUST be created next to `spec.md` (i.e., `.work/<task-id>/report.md`).

