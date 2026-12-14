# Implement one assigned checklist task

This prompt supports a single implementation assignment selected from a plan
checklist. The caller supplies the exact selected item and its context.

## Checklist markers

- `[ ]`: task is pending.
- `[-]`: task is selected, in progress, or was interrupted.
- `[x]`: implementation completed successfully.

Treat markers as read-only context. Do not change checklist markers, workflow
metadata, record status, `task.currentStep`, or execute post-success actions.

## Assigned task

1. Read the supplied plan and exact checklist item.
2. Implement only that item, following the plan and implementation reference.
   If it is marked `[-]`, inspect and account for partial changes from its earlier
   attempt. When the caller supplies an attempt ID or recovery handoff, use it
   to identify the prior work and avoid repeating completed effects.
3. Report success or failure, what changed, and any partial work or blocker. On
   failure, include the required structured recovery handoff from
   `subagent.md`, identifying this exact attempt, observed evidence, completed
   work, unresolved work, and a safe next action or why recovery is blocked or
   exhausted. Do not select another item or dispatch another worker.

Project-level checks are handled separately. Report only whether the assigned
implementation work is complete.
