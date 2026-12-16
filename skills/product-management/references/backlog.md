# Backlog protocol

This file is the product-management protocol for the consuming
project’s `docs/backlog.md`.

When a backlog is active, the consuming project’s `docs/backlog.md`
is an ordered list in `docs/`, a sibling of `docs/plan.md` when that
file exists. The backlog may exist while `docs/plan.md` is absent.
Produce and maintain that list from this protocol.

Work that is not subject to automation is specified under the
consuming project’s `docs/` as a `docs/backlog.md` line plus
`docs/<item-id>/spec.md`, or as an update to an existing
folder-bearing backlog item’s spec. Do not invent another classifier.
Work that is subject to automation still sorts into `docs/plan.md`
plus `docs/<item-id>/`; do not replace that path with the backlog.

## Item format

Each backlog item uses the same item-line shape as a plan item in
[references/plan.md](plan.md): checkbox first, `[ ]` open, `[-]`
claimed, `[x]` done, `[~]` canceled; three kebab-case words;
`Depends on:`; blocker markup (`**BLOCKED**`, `Blocker:`,
`spec.md#blocker`); and `docs/<item-id>/spec.md` as the entry point.
That shared format is the item-line shape. Do not copy claim-time
branch-slug allocation from the plan list into this file as a
backlog claim step.

Item IDs remain three kebab-case words with no new letter prefix
beside `F` / `S`. IDs are never reused and must be unique across
whichever of `docs/plan.md` and `docs/backlog.md` exist, because
both lists share `docs/<item-id>/`.

`Depends on:` on a backlog line refers to other backlog item IDs
or `none`. Do not put a plan item ID on a backlog `Depends on:`.

## Not subject to automation

The backlog is not auto-executed. State that with these rules only;
do not add further automation machinery:

- Do not run the plan operator prompt (`Implement the next item in docs/plan.md.`) against `docs/backlog.md`.
- Do not auto-select the next `[ ]` backlog item. There is no
  top-to-bottom next-item rule on the backlog.
- Work a backlog item only when the operator names it.

Do not add a backlog operator prompt. Do not treat a remote branch
as a backlog claim. Do not send backlog items through plan
next-item selection. Do not route follow-up discovered while
executing a plan item onto the backlog.

## Assessment

Even though backlog work is not automated, assess every backlog
item for `Depends on:`, blocker state, and list order.

Insert, reorder, and rewrite `Depends on:` in dependency order on
this list: every listed dependency above the item, every dependent
below it. Keep the list a valid DAG.

Mark an external precondition with `[ ]`, `**BLOCKED**`, a
`Blocker:` field, and `spec.md#blocker` using
[references/blockers.md](blockers.md). Do not duplicate that mark,
Decision, or clear-in-place prompt here. Do not require
`docs/plan.md` to exist before marking a backlog blocker.

If the work belongs to an existing item that still has a
`docs/<item-id>/` folder on this list, record it in that item’s
spec. Do not create a duplicate ID. Otherwise mint a new
three-word ID that is unused on whichever of `docs/plan.md` and
`docs/backlog.md` exist, add `docs/<item-id>/spec.md`, and insert
the line in dependency order. Unresolved gaps on a backlog item
become blocked backlog items or labeled questions in that item’s
spec.

Example (generic). A valid backlog DAG with one dependency other
than `none` and a blocked `[ ]` line.

```text
[ ] - Export workspace report, [references](./export-workspace-report/spec.md)
  - ID: `export-workspace-report` · Depends on: none
  - Acceptance: a workspace owner can export a report of members.

[ ] - **BLOCKED** Share workspace report, [references](./share-workspace-report/spec.md)
  - ID: `share-workspace-report` · Depends on: `export-workspace-report`
  - Blocker: outbound sharing requires a signed export recipient; see [blocker](./share-workspace-report/spec.md#blocker).
  - Acceptance: a workspace owner can share an exported report with a named recipient.
```

## Maintaining the backlog

Insert, block, cancel, and reopen backlog items the same way as
plan items. Insert, cancel, and reopen using **Maintaining the
plan** in [references/plan.md](plan.md). Mark, named-item-only
work, Decision, and clear-in-place using
[references/blockers.md](blockers.md). Do not duplicate a claim,
implement, or close procedure here.

When the backlog is empty, remove `docs/backlog.md`. Keep this
protocol for future backlogs. Plan completion (`remove docs/plan.md`)
is not this empty-file rule.
