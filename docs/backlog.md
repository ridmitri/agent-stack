# Agents Stack backlog

Follow [backlog management](../AGENTS.md#backlog-management). This list is not a plan and is not subject to automation.

## Items

[ ] - Default nested checklist loops to a single shot and group simple plans, [references](./nested-loop-dispatch/spec.md)
  - ID: `nested-loop-dispatch` · Depends on: none
  - Acceptance: `kind: loop` stays the default for checklist implementation, and a nested second-order checklist is completed in one subagent assignment rather than one worker per child checkbox.
  - Acceptance: plan and quality-assurance writers collapse simple work (at most 5 items and at most 10 unique files) into one first-order item with nested second-order checklists.
