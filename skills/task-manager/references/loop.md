# Implement the assigned checklist loop unit

This prompt supports one implementation assignment from a plan checklist.
The caller supplies the assignment and its context.

When the checklist artifact has only first-order items, the assignment is
one selected first-order item. When the artifact contains any nested
second-order checklists, the assignment is the whole artifact: every
remaining unresolved first-order and nested item, skipping already `[x]`
items.

## Checklist markers

- `[ ]`: task is pending.
- `[-]`: task is selected, in progress, or was interrupted.
- `[x]`: implementation completed successfully.

Treat markers as read-only context. Do not change checklist markers, workflow
metadata, record status, `task.currentStep`, or execute post-success actions.

## Assigned task

1. Read the supplied plan and assignment.
2. Implement only that assignment, following the plan and implementation reference.
   If it is marked `[-]`, inspect and account for partial changes from its earlier
   attempt. When the caller supplies an attempt ID or recovery handoff, use it
   to identify the prior work and avoid repeating completed effects. For a
   whole-artifact assignment, complete every remaining unresolved task,
   including nested second-order items; do not redo `[x]` items and do not
   stop after the first nested item.
3. Report success or failure, what changed, and any partial work or blocker. On
   failure, report what failed, evidence, completed changes, remaining work,
   and the next safe action. The orchestrator owns recovery and dispatch. Do not
   select another item or change workflow state.

Project-level checks are handled separately. Report only whether the assigned
implementation work is complete.
