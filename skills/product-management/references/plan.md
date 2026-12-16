# Plan protocol

This file is the product-management protocol for the consuming
project’s `docs/plan.md`.

When a plan is active, the consuming project’s `docs/plan.md` is the
delivery list. Produce and operate that list from this protocol.
[references/backlog.md](backlog.md) applies this same protocol to
`docs/backlog.md` and overrides only automation.

Each plan item is one workable, user-visible capability with verifiable
acceptance. The product entry point per item is `docs/<item-id>/spec.md`.

## Operator prompt

```text
Implement the next item in docs/plan.md.
```

This prompt reads `docs/plan.md` only. Do not run it against
`docs/backlog.md`.

## Plan format

Keep one ordered list in `docs/plan.md`. Each item:

```text
[ ] - <Title>, [references](./<item-id>/spec.md)
  - ID: `<item-id>` · Depends on: `<dependency-id>`, ...
  - Acceptance: <verifiable criterion>
```

- Markers, checkbox first: `[ ]` open, `[-]` claimed, `[x]` done, `[~]` canceled.
- Use `Depends on: none` when there are no dependencies. `Depends on:`
  refers to item IDs.
- For a blocked item, prefix the title with `**BLOCKED**` and add a `Blocker:`
  field with a short explanation and a link to that item’s `spec.md#blocker`.
  Keep the item in place. Blocked items stay `[ ]`.
- Item ID: three kebab-case words, never reused across whichever of
  `docs/plan.md` and `docs/backlog.md` exist. That ID is the folder name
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
what holds each open item. This selection reads `docs/plan.md` only. It
does not wait on a backlog line.

## Follow-up during execution

When executing a regular plan item, further work is follow-up when it is not
already a plan item and is not already in-scope content of the current item’s
`docs/<item-id>/spec.md`. Informal notes in that folder that describe other
delivery work are still follow-up. Specify follow-up under the consuming
project’s `docs/`. Do not leave it only in chat or outside `docs/`. General
insert, cancel, and reopen during plan maintenance are not this duty; those
stay in **Maintaining the plan**. This duty reads `docs/plan.md` only and
stays plan-only.

- Assess every line in `docs/plan.md` (open `[ ]`, claimed `[-]`, done `[x]`,
  canceled `[~]`), not only the item in progress. Already-covered work does
  not get a new plan line.
- If the discovery belongs to an existing item that still has a
  `docs/<item-id>/` folder (open `[ ]` or claimed `[-]`, including the current
  item when it is the same capability), record it in that item’s spec. Do not
  create a duplicate ID.
- If it already appears as a done `[x]` or canceled `[~]` line, do not reuse
  that ID. Reopen a done item that no longer meets acceptance. Mint a new ID
  only for a distinct capability.
- Otherwise give it the same shape as any plan item: three kebab-case words,
  `docs/<item-id>/spec.md` as the entry point, and supporting files in that
  folder as needed.
- If it is a blocker or a dependency (`Depends on:` either direction), insert
  it in dependency order (every listed dependency above it, every dependent
  below it), rewrite affected `Depends on:` fields, and leave next-item
  selection to the updated list. Do not append a DAG-relevant follow-up at the
  end without those fixes.
- Mark an external precondition with `**BLOCKED**`, a `Blocker:` field, and
  `spec.md#blocker` using [references/blockers.md](blockers.md). Do not
  duplicate that mark, Decision, or clear-in-place prompt here.
- If a claimed item gains an unmet dependency, restore `[ ]`. If an item
  (including the current one) is blocked by an external precondition, it is
  `[ ]` with `**BLOCKED**`, even if it had been `[-]`. When restoring `[ ]`
  from `[-]`, drop the branch-slug title prefix and keep `references`, matching
  the open or blocked-open line shape.
- A follow-up that only depends on the current item (the current item does not
  depend on it, and it is not an external blocker of the current item) still
  gets DAG order and `Depends on:` updates. It does not by itself unclaim the
  current item or halt that item’s close path.
- Independent follow-up that is neither a blocker nor a dependency still gets
  a `docs/` spec and a plan line in dependency order. It does not by itself
  halt or reshape the current item’s close path.
- Put every `docs/plan.md` change required by the follow-up (new lines,
  reordering, `Depends on:`, blocker markup, links into `docs/<item-id>/`) on
  the same branch and in the same pull request as the discovering item,
  including when that item is restored to `[ ]` or marked `**BLOCKED**`. After
  that branch merges, the next reader of `docs/plan.md` already sees the
  updated plan. Do not defer those edits to a later pull request or to a
  post-merge maintainer pass. Several discoveries in one execution are each
  assessed and specified; all of those plan edits land in that same pull
  request.

Example (generic). A follow-up that only depends on the claimed item sits
below it. Claimed lines still depend only on `[x]` or `[~]`. The claimed item
stays `[-]`.

```text
[x] - [<TICKER>-<NNN>_create_team_workspace] Create team workspace
  - ID: `create-team-workspace` · Depends on: none
  - Acceptance: a user can create a workspace.
  - Evidence: verification recorded on the item’s branch.

[-] - [<TICKER>-<NNN>_invite_workspace_member] Invite workspace member, [references](./invite-workspace-member/spec.md)
  - ID: `invite-workspace-member` · Depends on: `create-team-workspace`
  - Acceptance: a workspace owner can invite another user.

[ ] - Revoke workspace invite, [references](./revoke-workspace-invite/spec.md)
  - ID: `revoke-workspace-invite` · Depends on: `invite-workspace-member`
  - Acceptance: a workspace owner can revoke a pending invite.
```

When the current item depends on the follow-up, restore that item to `[ ]`
(drop the branch-slug title prefix, keep `references`) so next-item selection
reads a valid DAG.

```text
[x] - [<TICKER>-<NNN>_create_team_workspace] Create team workspace
  - ID: `create-team-workspace` · Depends on: none
  - Acceptance: a user can create a workspace.
  - Evidence: verification recorded on the item’s branch.

[ ] - Verify member identity, [references](./verify-member-identity/spec.md)
  - ID: `verify-member-identity` · Depends on: `create-team-workspace`
  - Acceptance: invitees complete identity verification before joining.

[ ] - Invite workspace member, [references](./invite-workspace-member/spec.md)
  - ID: `invite-workspace-member` · Depends on: `create-team-workspace`, `verify-member-identity`
  - Acceptance: a workspace owner can invite another user.
```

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
