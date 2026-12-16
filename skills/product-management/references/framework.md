# Product delivery framework

This document describes the workflow for agentic product management.

Durable feature and system-design documents are optional product inputs. Delivery is one ordered list in the consuming project’s `docs/plan.md`, with a folder `docs/<item-id>/` per item. Each plan item is implemented through the task skill (spec → plan → implement → verify).

Produce and operate `docs/plan.md` using [references/plan.md](plan.md). Do not treat `.work/<task-id>/plan.md` as the product delivery list; that file belongs to the task skill.

## Identifiers and abbreviations

Use only the prefixes in this table. Do not invent other letter codes (for example P, T, E, UN, or PR/TR).

| Prefix | Name | Meaning | Allowed ID form | Example |
| --- | --- | --- | --- | --- |
| **F** | Feature | Optional durable user-facing capability in the product definition. Features address user needs and remain stable across plan items. They are not plan item IDs. | `Fn` | F1 |
| **S** | System design | Optional durable technical contract, invariant, component, or design unit in the system design. They are not plan item IDs. | `Sn` | S1 |

**Plan item IDs are not letter prefixes.** Each plan item uses three kebab-case words, never reused, for example `create-team-workspace`. That ID is the folder name under `docs/`. Do not use F or S identifiers as `docs/plan.md` item IDs.

**Numbering**

- When feature or system-design documents are used, number them with sequential integers starting at 1: `F1`, `S1`.
- Plan items are not numbered with letter prefixes. Informal notes live in the item folder and have no ID prefix. Owner outcomes use a `Decision` heading in that item’s `spec.md`, not a letter prefix.

**Terms that are not ID prefixes**

- **DAG** — directed acyclic graph of plan-item dependencies. Write ``Depends on: `create-team-workspace` ``, not a letter-prefixed ID.
- **Spec / Plan / Implementation / Verification** — stages of the task skill for one plan item. Do not abbreviate them as S, P, I, or V identifiers.

## Project structure

```text
Durable inputs (optional; not the delivery list)
├── Features — F1, F2, F3
└── System Design — S1, S2, S3
        ↓
docs/plan.md
├── create-team-workspace
├── invite-workspace-member
└── switch-workspace-context
        ↓
docs/<item-id>/
├── spec.md
└── supporting documents
```

F and S documents support writing and maintaining `docs/plan.md` and each item’s `spec.md`. If they persist as files, store them as supporting documents in the folder of the latest open item that needs them, with links from earlier items.

## Execution happens at the plan-item level

```text
Plan item (three kebab-case words)
↓
Task skill
├── Spec
├── Plan
├── Implementation
└── Verification
```

The product entry point per item is `docs/<item-id>/spec.md`. Inner task artifacts stay in `.work/<task-id>/` under the task skill. Follow [references/plan.md](plan.md) for Select, Claim, Implement, Close, and plan maintenance.

## Plan items

Each plan item must be one workable, user-visible capability with verifiable acceptance, not a workstream or a system state.

- **Good:** A user can access the dashboard.
- **Bad:** Dashboard UI and API.

Each item maps to one pass through the task skill and serves as that task’s spec input.

This is the **hardest part** because it requires adjusting the scope of each plan item so that it is workable in a single task. Conversely, task scope can inflate to address the item fully.

In case of a scope mismatch between tasks and plan items, the escape hatch is to be defined empirically after multiple iterations following this framework.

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

`Depends on:` is the DAG. Execution procedure, branch slugs, and how to maintain this list are in [references/plan.md](plan.md).
