# Backlog protocol

Read [references/plan.md](plan.md) and apply it to the consuming
project’s `docs/backlog.md`. Substitute `docs/backlog.md` for
`docs/plan.md` in that protocol except where this file overrides it.

The two lists share item format, IDs, `Depends on:`, blockers,
`docs/<item-id>/` folders, and maintenance. From the consuming
repository’s perspective they are the same kind of list. The only
difference is automation, which is controlled outside this bundle.

When a backlog is active, `docs/backlog.md` may exist beside
`docs/plan.md` or while `docs/plan.md` is absent.

## Overrides

- **Operator prompt** and **Next item** do not apply. Do not run
  `Implement the next item in docs/plan.md.` against `docs/backlog.md`.
  Do not auto-select the next `[ ]` backlog item. Work a backlog item
  only when the operator names it.
- When this list is empty, remove `docs/backlog.md`. Keep this protocol
  for future backlogs. Plan completion (`remove docs/plan.md`) is not
  this empty-file rule.
