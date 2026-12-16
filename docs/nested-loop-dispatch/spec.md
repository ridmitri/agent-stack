# Default nested checklist loops to a single shot and group simple plans

Backlog item `nested-loop-dispatch` in [backlog.md](../backlog.md).

A first implementation on `ASTK-017_default_loop_nested` was discarded: the nested `kind: loop` protocol was too complicated and needs refinement before it ships.

## Goal

Change the task-manager orchestrator protocol and the planning / quality-assurance references so that:

1. `kind: loop` remains the default for checklist implementation, and when the checklist artifact contains nested second-order checklists a single subagent run completes all remaining unresolved tasks in that artifact in one shot.
2. Plan and quality-assurance writers account for plan complexity: when the work is simple (at most 5 items and at most 10 unique files those entries would change), group those entries into a single first-order plan item.

## Current protocol

Checklist implementation is a `kind: loop` record. The orchestrator selects the next unresolved item, marks it `[-]`, and dispatches a fresh worker for that item only. `references/loop.md` and `references/implement.md` require the worker to implement only the supplied item, commit that item, and stop.

`kind` is optional: omit it for a single agent assignment; set `kind: loop` for checklist items.

Planning and quality-assurance references ask for coherent grouping and assume a first-order checklist that the loop consumes one item at a time. There is no nested second-order checklist dispatch rule and no complexity threshold that collapses a small plan into one first-order item.

## Nested second-order checklists

A first-order checklist item is a top-level `- [ ]` / `[-]` / `[x]` entry in the checklist artifact (typically `plan.md`, `iteration_N.md`, or `quality_assessment.md`).

A nested second-order checklist is a Markdown checklist nested under a first-order item: child lines that themselves use `- [ ]` (or `[-]` / `[x]`), not ordinary nested detail bullets such as **Problem**, **Affected files**, or **Concrete changes**.

Nested non-checkbox detail under a task is not a second-order checklist and does not by itself trigger single-shot loop behavior.

## Loop default and single-shot nested execution

Keep `kind: loop` as the default for implementing a checklist. Do not drop `kind: loop` in favor of a single non-loop assignment merely because the checklist was grouped or contains nested items.

When the checklist artifact contains nested second-order checklists, one subagent assignment should complete every remaining unresolved task in that artifact, including nested items, without dispatching a fresh worker per nested checkbox. Already `[x]` items stay complete.

When the checklist artifact has only first-order items, keep the existing one-item-per-dispatch loop.

Update the loop contract in:

- `skills/task-manager/references/orchestrator.md`
- `skills/task-manager/references/loop.md`
- `skills/task-manager/references/implement.md`
- `skills/task-manager/SKILL.md`
- `skills/task-manager/README.md` only as far as commit-unit and implementation-loop guidance must stay consistent

The previous attempt added first-order vs second-order definitions, a whole-artifact dispatch branch, and matching worker-scope text. Refine that design so it is simpler to follow before shipping it.

## Complexity-aware plan and quality-assurance grouping

Update `references/plan.md`, `references/quality_fe.md`, and `references/quality_be.md` so they judge plan complexity before emitting a first-order checklist.

If the planned work is simple — at most 5 items and at most 10 unique files those entries would change — group those entries into a single first-order plan item. Preserve the grouped entries as nested second-order checklists under that item.

If either bound is exceeded, keep separate first-order items.

Apply the same threshold to quality-assurance checklists in `quality_assessment.md`. Layer grouping, surgical scope, and other quality rules still apply inside the grouped item.

## Scope

In scope: the task-manager protocol and guidance that define `kind: loop`, checklist dispatch, plan checklists, and quality-assurance checklists.

Out of scope unless required to keep those references consistent: new record kinds, human gates, changes to checks / cleanup / testing references, product-management, or copies of the skill outside `skills/task-manager/`.

The owned bundle is `skills/task-manager/`. Do not treat copies under `.agents/skills/` or `.claude/skills/` as the source to edit.
