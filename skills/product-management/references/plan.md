# Plan protocol

This file is the product-management protocol for the consuming
project’s `docs/plan.md`.

When a plan is active, the consuming project’s `docs/plan.md` is the
delivery list. Produce and operate that list from this protocol.

Each plan item is one workable, user-visible capability with verifiable
acceptance. The product entry point per item is `docs/<item-id>/spec.md`.

## Operator prompt

```text
Implement the next item in docs/plan.md.
```

## Plan format

Keep one ordered list in `docs/plan.md`. Each item:

```text
[ ] - <Title>, [references](./<item-id>/spec.md)
  - ID: `<item-id>` · Depends on: `<dependency-id>`, ...
  - Acceptance: <verifiable criterion>
```

- Markers, checkbox first: `[ ]` open, `[-]` claimed, `[x]` done, `[~]` canceled.
- Use `Depends on: none` when there are no dependencies.
- For a blocked item, prefix the title with `**BLOCKED**` and add a `Blocker:`
  field with a short explanation and a link to that item’s `spec.md#blocker`.
  Keep the item in place. Blocked items stay `[ ]`.
- Item ID: three kebab-case words, never reused. That ID is the folder name
  under `docs/`. Before a claim, refer to items by this ID.
- Branch slug: the same three words in snake case, prefixed with the consuming
  project’s ticker and the number allocated at claim time:
  `<TICKER>-<NNN>_create_team_workspace`. Read the ticker from that project’s
  `AGENTS.md`. Do not hardcode a ticker. Do not pre-allocate numbers. The agent
  that claims the item allocates the next unused number. If it is unclear which
  number to increment, use `001`. If that `AGENTS.md` has no ticker, stop and
  report; do not invent one.
- Entry point per item: `docs/<item-id>/spec.md`. Shared documents live in the
  folder of the latest open item that needs them, with links from earlier items.

Example (generic). A claimed item’s dependencies are already `[x]` or `[~]`.
Open items, including blocked `[ ]` lines, may still depend on earlier items
that are not done. Blocked items stay `[ ]` with a `**BLOCKED**` title prefix.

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

Done lines keep the branch prefix and `Evidence:` and drop the `references`
link after the item folder is deleted.

## Next item

The next item is the first `[ ]` line, from top to bottom, with no blocker
and with all dependencies marked `[x]` or `[~]`. If none qualify, report
what holds each open item.

## Maintaining the plan

- Work on a blocked item only when the prompt names it. For a decision, write
  the options in its spec, ask the owner, and record the outcome under
  `Decision`. Define any acceptance criteria that depended on the outcome.
- When a blocker is resolved, remove `**BLOCKED**` from the title and delete
  the `Blocker:` field. Keep the item in the same position.
- Insert new items in dependency order with their supporting folders. Cancel an
  item by marking it `[~]` and appending the reason. Keep the item line. Move
  documents still needed by later open items, update their links, then remove
  the canceled item’s folder.
- If a completed item no longer meets its acceptance criteria in code, reopen
  it and restore its folder with a description of the gap. When the plan is
  complete, remove `docs/plan.md`. Keep this protocol for future plans.
