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
    help: >-
      Turn a request or draft spec into spec.md. Use the existing spec scaffold when
      task setup supplied one.
    agent: engineer
    inputs:
      - skill task-manager/references/spec.md
      - <raw user request or draft specification path>
    outputs: [spec.md]
    status: todo

  - id: research
    help: >-
      Read spec.md and trace the relevant behavior in the source. Save the findings
      and evidence in research.md for planning.
    agent: worker
    inputs:
      - skill task-manager/references/research.md
      - spec.md
    outputs: [research.md]
    status: todo

  - id: plan
    help: >-
      Write an ordered implementation checklist. Use research.md when available. If
      planning inspects the source directly, remove that input. Use implement.md
      alone for direct work. Add grilling only on request, before work that needs
      its findings.
    agent: engineer
    inputs:
      - skill task-manager/references/plan.md
      - spec.md
      - research.md
    outputs: [plan.md]
    status: todo

  - id: plan-verification
    help: >-
      Review plan.md against the spec before implementation. Apply corrections to
      the plan and save decisions in plan_decisions.md. Leave dependent work pending
      if attempts run out.
    kind: checks
    limit: 50
    count: 0
    agent: engineer
    inputs:
      - skill task-manager/references/plan_verification.md
      - spec.md
      - plan.md
    outputs: [plan.md, plan_decisions.md]
    status: todo

  - id: iteration-N-iterate
    help: >-
      Use the next unused iteration number for N. Scope the follow-up in
      iteration_N_spec.md. Include research.md when available and relevant.
    agent: engineer
    inputs:
      - skill task-manager/references/iterate.md
      - research.md
      - <user-provided iteration request>
    outputs: [iteration_N_spec.md]
    status: todo

  - id: iteration-N-plan
    help: >-
      Build iteration_N.md from the iteration spec and relevant research. Use that
      file and the iteration spec as inputs to the implementation loop. Prefix
      iteration loop and check IDs with iteration-N-.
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
    help: >-
      Read and update iteration_N.md under the bounded plan check. Record findings
      in plan_decisions.md before dependent implementation.
    kind: checks
    limit: 50
    count: 0
    agent: engineer
    inputs:
      - skill task-manager/references/plan_verification.md
      - iteration_N_spec.md
      - iteration_N.md
    outputs: [iteration_N.md, plan_decisions.md]
    status: todo

  - id: loop-tasks
    help: >-
      Run the implementation checklist one item at a time after any required plan
      verification. Use the declared plan to select work.
    kind: loop
    agent: worker
    inputs:
      - skill task-manager/references/loop.md
      - skill task-manager/references/implement.md
      - spec.md
      - plan.md
    outputs: []
    status: todo

  - id: build_verification
    help: >-
      Run the project checks after implementation. Record commands and results.
    agent: clanker
    inputs:
      - skill task-manager/references/checks.md
    outputs: []
    status: todo

  - id: quality-assessment
    help: >-
      Add after implementation and before project checks. Use quality_fe.md for
      frontend work, quality_be.md for backend or infrastructure, and both for mixed
      work.
    agent: engineer
    inputs:
      - skill task-manager/references/quality_fe.md
      - spec.md
      - plan.md
    outputs: [quality_assessment.md]
    status: todo

  - id: quality-assessment-gaps
    help: >-
      Ask the operator to record accept, reject, or defer decisions in the
      assessment where a decision is needed.
    agent: null
    kind: human
    inputs:
      - quality_assessment.md
      - Record accept, reject, or defer on every task that needs a human decision. Write the chosen path into this file. You may also edit tasks; those edits will be kept.
    outputs: [quality_assessment.md]
    status: manual

  - id: reconcile-quality
    help: >-
      Apply the recorded quality decisions to the assessment before remediation.
      Preserve the operator’s edits.
    agent: engineer
    inputs:
      - quality_assessment.md
      - Require quality-assessment-gaps to be done and its decisions recorded in quality_assessment.md.
      - |
        Reconcile the assessment with the addressed review comments.
        Use the current assessment as the base and keep any human edits already in it.
        Apply every resolved item from the gaps file that is not already reflected.
        Do not revert human edits. Do not re-open product decisions. Do not add new scope.
    outputs: [quality_assessment.md]
    status: todo

  - id: quality-remediation
    help: >-
      Run the remediation checklist in the reconciled quality assessment.
    kind: loop
    agent: worker
    inputs:
      - skill task-manager/references/loop.md
      - skill task-manager/references/implement.md
      - spec.md
      - quality_assessment.md
    outputs: []
    status: todo

  - id: prepare-manual-testing
    help: >-
      Add on request after implementation and checks. Use testing_fe.md for
      testing.md, testing_api.md for testing.sh, or a setup and validation prompt
      for tooling. Include the spec, plan, available check evidence, and supplied
      testing URLs. Report missing URLs. Preserve testing_env.sh and prior results.
      Use distinct output paths for iterations.
    agent: clanker
    inputs:
      - skill task-manager/references/testing_fe.md
      - spec.md
      - plan.md
    outputs: [testing.md]
    status: todo

  - id: manual-testing
    help: >-
      Give the operator the prepared artifacts and collect observed results. For
      mixed work, run preparation records in order and list all artifacts as inputs
      and outputs on one human record. Reuse an existing pending record.
    agent: null
    kind: human
    inputs:
      - testing.md
      - Perform the documented tests and record observed results in testing.md.
    outputs: [testing.md]
    status: manual

  - id: ux-checks
    help: >-
      Use testing.md as the checklist. Start when authorized browser access is
      available. Save updated observations and a replay script. Report missing
      access as a blocker.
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

- Run unattended by default. Save blockers and end the run when work requires
  a human decision.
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

Use `workflow_templates` as a source for workflow design.
The workflow must include all steps necessary to achive the task goal. Use `help` field to decide if the record fits to the workflow. Do not include `help` in the .meta file. 

Do not include `kind: human` steps unless prompted by the operator.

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

1. Use the named checklist or the only checklist in `inputs`. If there are
   several, use `plan.md` or report the ambiguity.
2. Mark the next unresolved item `[-]`. Dispatch a fresh worker for that item.
3. Verify the task commit and mark the item `[x]`. On failure, leave it `[-]`
   and inspect commits and partial work before retrying.
4. Mark the record `done` when all items are `[x]`.

#### Build verification

- Use `checks.md` to run the declared checks. Report commands and results.
- Keep the record `in-progress` during repairs. Rerun the affected checks.

#### Specification result

- Verify the declared spec. Save its domain and ticket link when supplied.
- Apply workflow recommendations within scope using **Save workflow changes**.
  Continue with the saved workflow.

#### Plan verification

1. Use `plan_verification.md`. Before dispatch, require `count < limit`,
   increment `count`, and save the attempt ID.
2. On resume, reuse the saved ID and count until the result is applied.
3. Apply each result once. Verify its entry in `plan_decisions.md` before
   marking the record `done`.
4. Retry clear repairs while attempts remain. Save unresolved findings on exhaustion.

## Step 3. Finish or stop the run

- When no record is eligible, report completion or the blocker and what is needed.
- Save the blocked record, missing prerequisite, and required evidence. Preserve
  prior evidence and read the saved workflow again on the next run.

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
  checklist items, `checks` for bounded plan verification, or `human` for a
  person to act and record a result.
- **`parallel-run-id`** — Optional batch ID. Records with the same value run
  concurrently and complete as one batch.
- **`limit` and `count`** — Integers for `kind: checks`. `limit` is the maximum
  attempts and `count` starts at zero. Reserve one count per new attempt.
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

- Copy the records you need from `workflow_patterns`. Use `help` to
  choose and adapt a pattern. Omit all fields starting with `_` from the saved
  workflow.
- Save records in dependency order. Reuse matching pending records.
- Preserve completed records, active attempts, existing edits, and human decisions.
