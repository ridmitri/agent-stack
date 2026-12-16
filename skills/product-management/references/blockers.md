# Specify blockers

Call this prompt when the affected item is on either existing list (`docs/plan.md` or `docs/backlog.md`). Do not require `docs/plan.md` to exist before marking a backlog blocker.

Blockers are a state of an item, not a separate ID type. Keep the affected item in place. Do not invent a backlog-specific blocker ID type.

## Required input

The ordered list in `docs/plan.md` when that list exists, `docs/backlog.md` when that list exists, each item’s `docs/<item-id>/spec.md`, optional durable feature and system-design documents, and the current code.

## Operational guide

1. Identify blockers from the gaps-and-conflicts list, durable documents, and current code. A blocker is an external precondition that prevents implementing that item. Discovering an external precondition while executing an item uses this same mark protocol, including on the current item. When the discovery is a DAG dependency rather than an external precondition, follow [plan.md](plan.md) for a plan item and [backlog.md](backlog.md) for a backlog item. Do not invent a follow-up ID type for blockers.

2. Mark the affected item. Leave the marker `[ ]`. Prefix the title with `**BLOCKED**`. Add a `Blocker:` field with a short explanation and a link to that item’s `spec.md#blocker`. Write the `#blocker` section in `docs/<item-id>/spec.md`.

```text
[ ] - **BLOCKED** Switch workspace context, [references](./switch-workspace-context/spec.md)
  - ID: `switch-workspace-context` · Depends on: `invite-workspace-member`
  - Blocker: identity provider must support multi-membership; see [blocker](./switch-workspace-context/spec.md#blocker).
  - Acceptance: users in multiple workspaces can switch between them.
```

3. Work a blocked item only when the prompt names it. For a decision, write the options in the item spec, ask the owner, and record the outcome under `Decision`. Define any acceptance criteria that depended on the outcome.

4. When the blocker is resolved, remove `**BLOCKED**` from the title and delete the `Blocker:` field. Keep the item in the same position.
