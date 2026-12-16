# Plan protocol

This file is the product-management execution protocol at
`skills/product-management/references/plan.md`. It is not the consuming
project’s delivery list and not the inner implementation plan from the task
skill.

When a plan is active, the consuming project’s `docs/plan.md` is the task list.
Produce and operate that list from this protocol. Do not treat
`.work/<task-id>/plan.md` as the product delivery list; that file belongs to
the task skill.

Each plan item is one workable, user-visible capability with verifiable
acceptance. The product entry point per item is `docs/<item-id>/spec.md`. Inner
task artifacts (spec, research, plan, implement) stay in `.work/<task-id>/`
under the task skill.

## Operator prompt

```text
Implement the next item in docs/plan.md. Use the task skill.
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

## Implementing the next item

1. **Sync.** Fetch `origin main` when available and consult the plan on
   `origin/main`.
2. **Select.** Take the first `[ ]` item, from top to bottom, with no blocker
   and with all dependencies marked `[x]` or `[~]`. Before claiming, list
   remote branches. A remote branch ending in the item’s snake-case slug is an
   existing claim; do not claim that item. If none qualify, report what holds
   each open item and stop.
3. **Claim.** Create the branch and push the initial commit before any other
   work on the item. Change only the selected item’s line in that commit; mark
   it `[-]` and put the branch name at the beginning of the item, for example
   `[-] - [<TICKER>-<NNN>_invite_workspace_member] Invite workspace member, [references](./invite-workspace-member/spec.md)`.
   Allocate the ticker number in that commit; do not create numbers in advance.
4. **Implement and verify.** Use the task skill and the item’s acceptance
   criteria. Record any newly discovered conflict between the item docs and
   current code in the item’s spec.
5. **Close.** On the same branch, mark the item `[x]` and add an `Evidence:`
   field with the checks and verification results. Move any documents still
   needed by later open items and update their links before deleting the closed
   item’s folder. Drop the `references` link from the plan line once that
   folder is gone.
6. **Report.** Give the item, branch, PR, verification evidence, any unmet
   criteria, and any items added to the plan.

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
