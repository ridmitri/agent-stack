---
task:
  # project meta
  domain: <domain> # e.g. frontend, backend, developer-tooling; examples are non-exhaustive
  ticket: <ticket> # Jira or Linear ticket, GitHub issue, etc.

  # task meta
  projectPath: <projectPath>
  taskName: <taskName>
  branchName: <branchName>
  worktreeName: null # actual worktree identity while assigned
  activeTaskDirectory: <absoltePathToTaskFolder>
  activeTaskMetadata: <absoltePathToTaskFolder/.meta.taskId.yml>
  agentWorkingDirectory: <absoltePathToProject>
  currentStep: spec

  verification:
    # Optional testing links
    testURLs:
      - <devServerUrl> # http://127.0.0.1:3000/path?fixture=value#view | http://localhost:8080

workflow:
  - id: spec
    agent: engineer
    inputs:
      - skill task-manager/references/spec.md
      - spec.md
    outputs: [spec.md]
    status: todo
  - id: research
    agent: worker
    inputs:
      - skill task-manager/references/research.md
      - spec.md
    outputs: [research.md]
    status: todo
  - id: design
    agent: worker
    inputs:
      - spec.md
      - research.md
      - Design workflow based on the task requirements and goal. Update the meta file.
    outputs: []
    status: todo

workflow_templates:
  - id: spec
    agent: engineer
    inputs:
      - skill task-manager/references/spec.md
      - <raw user request or draft specification path>
    outputs: [spec.md]
    status: todo

  - id: research
    agent: worker
    inputs:
      - skill task-manager/references/research.md
      - spec.md
    outputs: [research.md]
    status: todo

  - id: plan
    agent: engineer
    inputs:
      - skill task-manager/references/plan.md
      - spec.md
      - research.md
    outputs: [plan.md]
    status: todo

  - id: plan-verification
    agent: engineer
    inputs:
      - skill task-manager/references/plan_verification.md
      - spec.md
      - plan.md
    outputs: [spec.md, plan.md, plan_decisions.md, plan_follow_up.md]
    status: todo

  - id: iteration-N-iterate
    agent: engineer
    inputs:
      - skill task-manager/references/iterate.md
      - research.md
      - <user-provided iteration request>
    outputs: [iteration_N_spec.md]
    status: todo

  - id: iteration-N-plan
    agent: engineer
    inputs:
      - skill task-manager/references/plan.md
      - iteration_N_spec.md
      - research.md
      - |
        Write iteration_N.md as the output plan. Use an Iteration N heading and
        include the iteration specification followed by the implementation plan.
    outputs: [iteration_N.md]
    status: todo

  - id: iteration-N-plan-verification
    agent: engineer
    inputs:
      - skill task-manager/references/plan_verification.md
      - iteration_N_spec.md
      - iteration_N.md
    outputs: [iteration_N_spec.md, iteration_N.md, plan_decisions.md, iteration_N_follow_up.md]
    status: todo

  - id: loop-tasks
    kind: loop
    # Nested second-order checklists default to one shot for the whole
    # artifact rather than per-child dispatch. First-order-only checklists
    # stay one unresolved first-order item per fresh worker.
    agent: worker
    inputs:
      - skill task-manager/references/loop.md
      - skill task-manager/references/implement.md
      - spec.md
      - plan.md
    outputs: []
    status: todo

  - id: build-verification
    agent: worker
    inputs:
      - skill task-manager/references/checks.md
    outputs: []
    status: todo

  - id: quality-assessment
    agent: engineer
    inputs:
      - skill task-manager/references/quality_fe.md
      - skill task-manager/references/quality_be.md
      - spec.md
      - plan.md
    outputs: [quality_assessment.md]
    status: todo

  - id: prepare-manual-testing
    agent: clanker
    inputs:
	  - skill task-manager/references/testing_fe.md
	  - skill task-manager/references/testing_api.md
	  - skill task-manager/references/testing_cli.md
      - spec.md
      - plan.md
    outputs: [testing.md, testing.sh]
    status: todo

  - id: manual-testing
    agent: null
    kind: human
    inputs:
      - testing.md
      - Perform the documented tests and record observed results in testing.md.
    outputs: [testing.md]
    status: manual

  - id: ux-checks
    agent: reviewer
    kind: loop
    inputs:
      - skill task-manager/references/ux_checks.md
      - testing.md
    outputs: [testing.md, testing_replay.js]
    status: todo

---

# Task orchestrator

Run the workflow in `.meta.<task-id>.yml`. Dispatch the work to the assigned
agent. Preserve edits and results saved by other agents or the operator.

- Run unattended by default. Save blockers and continue eligible work that can
  proceed independently. End the run when remaining work requires an operator.
- Resolve skill references and script paths from the loaded bundle. Run scripts
  by their resolved paths.

## Step 0. Select work

- Read the saved workflow. Select the first eligible `todo` record in list order.
- If the operator provides a task, use that task's workflow. If they name a
  record, select it once its prerequisites are met and no active attempt conflicts.

## Step 1. Prepare or resume

### Verify the checkout

1. Before implementation dispatch or an authorized commit, reread the task metadata.
2. If `task.worktreeName` is set, find that worktree and verify its path and
   branch against `task.agentWorkingDirectory` and `task.branchName`. Stop on a
   mismatch or missing worktree.
3. Otherwise, use `task.agentWorkingDirectory`. Verify its branch before an
   authorized commit.
4. Include the verified checkout details in the assignment. Follow repository
   Git rules and limit commits to task changes.

### Recover an attempt

1. Wait for the worker result or confirm the worker stopped before replacing it.
2. Read the saved result and inspect partial work. Retry a clear repair in scope.
3. Stop when a missing prerequisite, decision, or uncertain effect blocks progress.

### Workflow Design

Use `workflow_templates` and the execution patterns below to build a workflow
that covers the task goal. When a template has `options`, choose the applicable
variant and resolve its inputs and outputs into the saved record. Put worker
instructions in the saved `inputs` or in a reference listed there.

Do not include `kind: human` steps unless prompted by the operator.

#### Iterations

- Use the next unused iteration number for `N` and scope the follow-up in
  `iteration_N_spec.md`. Include `research.md` in the iteration inputs when
  available and relevant.
- Use `iteration_N_spec.md` and `iteration_N.md` as the implementation loop's
  spec and checklist. Prefix iteration loop and check IDs with `iteration-N-`.

## Step 2. Run records

### Check prerequisites

- Resolve the files listed in `inputs`. If a required file cannot be read,
  save its path and the record ID as the blocker. Leave the record undispatched.
- For a human prerequisite, require both `done` and the declared decision or
  evidence. Run unrelated eligible records.

### Dispatch and apply the result

1. Choose the execution pattern from `kind`. Report an unsupported kind.
2. Save `in-progress`, `task.currentStep`, and a unique `attemptId` before dispatch.
3. Give the worker its assignment, ordered inputs, and output paths. Include
   failure evidence and partial work on retry.
4. Verify the declared outputs, apply allowed metadata changes, and mark the
   record `done`. Select the next eligible `todo` record.

- For a parallel batch, dispatch its members together and wait for all results.
  Recover the batch before replacing an attempt.
- Apply an operator's explicit status change to the named record. An explicit
  `done` resumes selection immediately. Keep prior evidence and skip redispatch
  and repair verification. Check prerequisites for dependent records as usual.
- At an operator's request to stop at a human record, set `task.currentStep`
  to that record and keep its status.

### Execution patterns

#### Checklist loop

Start implementation after any required plan verification. Keep `kind: loop`.
Do not omit `kind` or switch to a single non-loop assignment because the
checklist was grouped or contains nested items. UX checks also use `kind: loop`
but follow the UX checks pattern.

A first-order item is a top-level `- [ ]` / `[-]` / `[x]` line in the
checklist artifact (`plan.md`, `iteration_N.md`, `quality_assessment.md`, or
the named/only checklist in `inputs`). A nested second-order checklist is
child lines that themselves use those checkbox markers. Nested non-checkbox
detail does not change dispatch.

1. Use the named checklist or the only checklist in `inputs`. If there are
   several, use `plan.md` or report the ambiguity.
2. If the artifact contains any nested second-order checklists, mark the
   in-progress unresolved first-order and nested items `[-]`. Dispatch one
   worker for the whole artifact. That assignment covers every remaining
   unresolved task, including nested second-order items. Skip already `[x]`
   items. The worker does not stop after the first nested item; do not
   dispatch a fresh worker per nested checkbox. Verify the assignment
   commit. On success, mark those in-progress items `[x]` and the record
   `done`. On failure, leave in-progress markers `[-]` and inspect commits
   and partial work before retrying.
3. If the artifact has only first-order items, mark the next unresolved
   first-order item `[-]`. Dispatch a fresh worker for that item. Verify the
   task commit and mark the item `[x]`. On failure, leave it `[-]` and
   inspect commits and partial work before retrying. Mark the record `done`
   when all first-order items are `[x]`.

#### Build verification

- After implementation, use `checks.md` to run the declared checks. Report
  commands and results.
- Keep the record `in-progress` during repairs. Rerun the affected checks.

#### Specification result

- Verify the declared spec. Save its domain and ticket link when supplied.
- Apply workflow recommendations within scope using **Save workflow changes**.
  Continue with the saved workflow.

#### Plan verification

1. Use `plan_verification.md` as a single assignment. Reserve and resume the
   attempt through the normal dispatch protocol. For a saved plan verification
   record with `kind: checks`, use the current template before a new dispatch.
   Preserve the saved evidence and recover any active attempt first.
2. Verify the updated plan, the specification, and the entry for this attempt
   in `plan_decisions.md`. When the result names a follow-up, verify the
   declared follow-up exists in the task folder and the moved items are absent
   from the active checklist. The follow-up output is required only when the
   review identifies operator blockers.
3. Apply the result once. If verification itself is blocked, save the
   prerequisite and evidence, and keep dependent records pending. When
   verification completes, mark it `done` and run the remaining actionable
   items through the normal implementation and verification records.
4. Report the follow-up path and what the operator needs to resolve. If every
   implementation item moved to the follow-up, leave the implementation and
   its dependent records pending. Resume that work when the operator resolves
   the blockers and returns the relevant items to the plan.

#### Manual testing

1. On request, add preparation records after implementation and checks.
   Choose the applicable options from `prepare-manual-testing`. Put the
   selected reference or tooling instructions first in each record's inputs.
   Include the spec, plan, available check evidence, and supplied testing URLs.
2. Ask the preparation worker to report missing URLs, preserve any existing
   `testing_env.sh` and prior results, and use distinct output paths for
   iterations. Give each preparation record a distinct ID and output path when
   multiple options apply.
3. Run preparation records in order for mixed work. Give the operator the
   prepared artifacts and collect observed results through one human record.
   List all prepared artifacts in that record's inputs and outputs. Reuse an
   existing pending record.

#### UX checks

- Start when authorized browser access is available. Report missing access as
  a blocker.

## Step 3. Finish or stop the run

- When no record is eligible, report completion or the blocker and what is needed.
- Save the blocked record, missing prerequisite, and required evidence. Preserve
  prior evidence and read the saved workflow again on the next run.
- When publication is authorized and there are implemented changes, follow the
  project's publication procedure. Include follow-up tasks in the PR comments
  when posting those comments is authorized.

## Workflow schema

The metadata file contains a `task` mapping and a flat, ordered `workflow` list.
Each workflow entry is one record. The list order governs ordinary selection.

### Task fields

- **`projectPath`** — Project path relative to the working directory used
  when the task was created. `.` means the project was that directory.
- **`taskName`** — Task ID used for the task folder and metadata file name.
- **`activeTaskDirectory`** — Absolute path to the task's artifacts under the
  canonical project's `.work/` directory. Use this location to find the project.
  Keep artifacts here when work runs in a separate checkout.
- **`activeTaskMetadata`** — Absolute path to this task's metadata file.
- **`branchName`** — Git branch assigned to the task.
- **`worktreeName`** — Name of the assigned worktree as verified with the
  worktree tool. For native Git, use the repository's worktree directory name.
  Missing or `null` means no worktree is assigned. The branch name is not
  a fallback.
- **`agentWorkingDirectory`** — Absolute checkout path for agent work. Save
  it with `worktreeName` when assigning a worktree.
- **`currentStep`** — ID of the active, stopped, or last completed record.
- **`domain`** — Optional scope such as frontend, backend, or infrastructure.
  Use it alongside the task's actual requirements.
- **`ticket`** — Optional URL for a Jira or Linear ticket, GitHub issue, or similar record.
- **`testURLs`** — Optional list of testing URLs. Preserve full URLs when
  passing them to a testing assignment.

### Record fields

- **`id`** — Required string. Unique within the workflow. Use this ID when
  naming a record or declaring a prerequisite.
- **`agent`** — Required agent name from the harness config. The skill assigns
  agents by name. Use `null` for `kind: human`.
- **`inputs`** — Required ordered list of task files, instructions, or skill
  references such as `skill task-manager/references/plan.md`. Declare required
  records and evidence here. For a human dependency, name the record and the
  decision or observed result required.
- **`outputs`** — Required list of artifact paths for the result. Use `[]`
  when the step has no artifact output. Verify the output reflects the result.
- **`status`** — Required record state. See **Record states**.
- **`kind`** — Optional. Omit for one agent assignment. Use `loop` for
  checklist implementation or `human` for a person to act and record a
  result. Checklist implementation keeps `kind: loop`; do not drop `kind`
  because the checklist was grouped or contains nested items. UX checks
  also use `kind: loop` but follow the UX checks pattern.
- **`parallel-run-id`** — Optional batch ID. Records with the same value run
  concurrently and complete as one batch.
- **`attemptId`** — Dispatch ID saved by the orchestrator. A retry gets a new
  ID. Resuming the same attempt reuses its ID.
- **`result`** — Saved outcome or blocker, with evidence needed for recovery.

### Record states

- **`todo`** — Ready for selection once prerequisites are met. Dispatch changes
  it to `in-progress`.
- **`in-progress`** — An attempt has been reserved. Verify its result before
  marking it `done`.
- **`done`** — Complete.
- **`manual`** — A person must act. Ordinary selection skips it. The person
  records the outcome before completion.
- **`failed`** — The attempt failed. Preserve the result and partial work.
  A retry sets it to `in-progress`.

### Save workflow changes

- Copy and adapt the records you need from `workflow_templates`. Save the
  resolved inputs and outputs. Omit `options` and any fields starting with
  `_` from the saved workflow.
- Save records in dependency order. Reuse matching pending records.
- Preserve completed records, active attempts, existing edits, and human decisions.
