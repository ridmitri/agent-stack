# Product delivery framework

This document describes the workflow for agentic product management.

Durable feature and system-design documents are optional product inputs. Delivery is the consuming project’s `docs/plan.md` plus an optional sibling `docs/backlog.md` that shares `docs/<item-id>/` and may exist while the plan file is absent. IDs must be unique across whichever lists exist.

Produce and operate `docs/plan.md` using [references/plan.md](plan.md). Produce and maintain `docs/backlog.md` by applying that same protocol; [references/backlog.md](backlog.md) only overrides automation.

## Identifiers and abbreviations

Use only the prefixes in this table. Do not invent other letter codes (for example P, T, E, UN, or PR/TR).

| Prefix | Name | Meaning | Allowed ID form | Example |
| --- | --- | --- | --- | --- |
| **F** | Feature | Optional durable user-facing capability in the product definition. Features address user needs and remain stable across plan items. They are not plan or backlog item IDs. | `Fn` | F1 |
| **S** | System design | Optional durable technical contract, invariant, component, or design unit in the system design. They are not plan or backlog item IDs. | `Sn` | S1 |

**Plan and backlog item IDs are not letter prefixes.** Each item uses three kebab-case words, never reused across whichever of `docs/plan.md` and `docs/backlog.md` exist, for example `create-team-workspace`. That ID is the folder name under `docs/`. Do not use F or S identifiers as plan or backlog item IDs.

**Numbering**

- When feature or system-design documents are used, number them with sequential integers starting at 1: `F1`, `S1`.
- Plan and backlog items are not numbered with letter prefixes. Informal notes live in the item folder and have no ID prefix. Owner outcomes use a `Decision` heading in that item’s `spec.md`, not a letter prefix.

Follow-up discovered while executing a plan item is not a new letter prefix. It is an ordinary plan item (three kebab-case words and `docs/<item-id>/`) or an update to an existing folder-bearing item’s spec.

Backlog items are ordinary items (or updates to an existing folder-bearing backlog item’s spec), not a new prefix. They use the plan protocol; [references/backlog.md](backlog.md) only overrides automation.

**Terms that are not ID prefixes**

- **DAG** — directed acyclic graph of plan-item dependencies. Write ``Depends on: `create-team-workspace` ``, not a letter-prefixed ID.
- **spec** and **plan** — ordinary words, not ID prefixes.
- **pull request** — ordinary wording, not an ID prefix.

## Project structure

```text
Durable inputs (optional; not the delivery list)
├── Features — F1, F2, F3
└── System Design — S1, S2, S3
        ↓
docs/plan.md                    docs/backlog.md (optional)
├── create-team-workspace       ├── export-workspace-report
├── invite-workspace-member     └── share-workspace-report
└── switch-workspace-context
        ↓
docs/<item-id>/
├── spec.md
└── supporting documents
```

Both lists share `docs/<item-id>/`. `docs/backlog.md` may exist while `docs/plan.md` is absent.

F and S documents support writing and maintaining `docs/plan.md`, optional `docs/backlog.md`, and each item’s `spec.md`. If they persist as files, store them as supporting documents in the folder of the latest open item that needs them, with links from earlier items.

The product entry point per item is `docs/<item-id>/spec.md`. List shape and maintenance live in [references/plan.md](plan.md). [references/backlog.md](backlog.md) applies that protocol to `docs/backlog.md`.

## Plan items

Each plan item must be one workable, user-visible capability with verifiable acceptance, not a workstream or a system state.

- **Good:** A user can access the dashboard.
- **Bad:** Dashboard UI and API.

This is the **hardest part** because it requires adjusting the scope of each plan item so that it is one capability with verifiable acceptance.

In case of a scope mismatch between a plan item and the capability it is meant to deliver, the escape hatch is to be defined empirically after multiple iterations following this framework.

## Plan list

Keep one ordered list in `docs/plan.md`. Markers, checkbox first: `[ ]` open, `[-]` claimed, `[x]` done, `[~]` canceled. Use `Depends on: none` when there are no dependencies. Blockers are a state of a plan item, not a separate ID type: prefix the title with `**BLOCKED**`, add a `Blocker:` field, and keep the item in place.

A claimed item’s dependencies are already `[x]` or `[~]`. Open items, including blocked `[ ]` lines, may still depend on earlier items that are not done. Blocked items stay `[ ]` with a `**BLOCKED**` title prefix.

```text
[x] - [<TICKER>-<NNN>_create_team_workspace] Create team workspace
  - ID: `create-team-workspace` · Depends on: none
  - Acceptance: a user can create a workspace.
  - Evidence: verification recorded on the item’s branch.

[-] - [<TICKER>-<NNN>_invite_workspace_member] Invite workspace member, [references](./invite-workspace-member/spec.md)
  - ID: `invite-workspace-member` · Depends on: `create-team-workspace`
  - Acceptance: a workspace owner can invite another user.

[ ] - **BLOCKED** Switch workspace context, [references](./switch-workspace-context/spec.md)
  - ID: `switch-workspace-context` · Depends on: `invite-workspace-member`
  - Blocker: identity provider must support multi-membership; see [blocker](./switch-workspace-context/spec.md#blocker).
  - Acceptance: users in multiple workspaces can switch between them.
```

`Depends on:` is the DAG of item IDs. When follow-up is DAG-relevant, `Depends on:` may be updated in either direction. Insertion order, next-item selection, and claimed-marker restore are in [references/plan.md](plan.md). Branch slugs and how to maintain this list are also there. [references/backlog.md](backlog.md) uses the same DAG rules and only overrides automation.
