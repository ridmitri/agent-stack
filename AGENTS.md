# Agents Stack

> Ticker: **ASTK**. Use the ticker as a prefix for all created tasks in this project.  e.g. `ASTK-011_settings_lock`.

Harness agnostic thin wrapper for managing agents.

## Task Management

1. The main source of documentation is the code.
2. Anything that is not yet implemented in code is in [./docs](./docs).
3. Docs must be formatted as a plan with to-do checkboxes. All other documents only support the plan items. As soon as an item is checked off because it is implemented in the code or is canceled, the corresponding docs must be removed. As each plan item may have multiple supporting docs, those docs must be placed in a folder.
4. Docs must be maintained by a scheduled job that assesses plans against the code and adjusts them. Setting up the scheduled job is out of scope for this document. If a plan is fully implemented, it must be removed. If any items fail verification (bugs) or are missing from the code, the plan must be adjusted and the corresponding items unchecked. The scheduled job does not assess [docs/backlog.md](./docs/backlog.md).
5. When work starts on a plan item, the initial branch commit must be pushed immediately, before any other work on the item. The commit must mark the current plan item with `[-]` and put the branch name at the beginning of the item, e.g., `[-] - [ASTK-011_settings_lock] Implement settings lock`. The agent working on the task creates the task number. Do not create numbers in advance. Use only slugs if you need a reference.

Keep durable project guidance in this root `AGENTS.md`. The code is the specification for implemented behavior. Documents under `docs/` exist only to support open plan or backlog items and should describe remaining work. Remove documentation for implemented or canceled work when closing an item, and retain only material needed by other open items in their supporting folders.

### Operating guide

- The branch slug must contain three words and omit articles and particles. Prefix it with the project ticker and the incremented task number. For example, “Fix user and the save button” becomes `ASTK-012_fix_user_save`. If it is unclear which number to increment, use `001`.
- Duplication guardrail: Before creating a new branch, list all remote branches and check whether an open branch matches one of the plan items. If one exists, stop and report it.
- Always delete the remote branch after merging it.

## Cloud and harness assets

Cloud sessions start from an initial prompt and this repository.

Use committed assets:

- This `AGENTS.md`
- Cursor agents at `.cursor/agents/`
- Codex agents at `agents/codex/`

Skill source lives under `skills/`. This repository does not install skills. Consuming packages install them individually.

When running task-manager, do not execute a workflow record on the parent agent. Spawn the record's `agent` name. Those names are cost tiers: `engineer` is complex, `worker` / `reviewer` / `designer` are regular, `clanker` is simple. If the harness cannot spawn the named agent, use the `model` from the matching harness agent file instead of the parent model.

## Roadmap execution protocol

When there is an active plan, use [docs/plan.md](./docs/plan.md) as the task list.

**AX**

```text
Implement the next item in docs/plan.md. Use the task-manager skill.
```

### Plan format

```text
[ ] - <Title>, [references](./<item-id>/spec.md)
  - ID: `<item-id>` · Depends on: `<dependency-id>`, ...
  - Acceptance: <verifiable criterion>
```

- Keep one list in dependency order. Use `[ ]` for open, `[-]` for claimed, `[x]` for done, and `[~]` for canceled. Use `Depends on: none` for an item without dependencies.
- For a blocked item, prefix its title with `**BLOCKED**` and add a `Blocker:` field with a short explanation and a link to the item's `spec.md#blocker`. Keep the item in place when adding or clearing a blocker.
- Use three words in kebab case for the item ID and never reuse it. Use the same words in snake case for the branch slug. For example, `nested-loop-dispatch` maps to `ASTK-<NNN>_nested_loop_dispatch`.
- Use `docs/<item-id>/spec.md` as the entry point for each item. Keep shared documents in the folder of the latest item that needs them, with links from earlier items.

### Implementing the next item

1. **Sync.** Fetch `origin main` when available and consult the plan on `origin/main`.
2. **Select.** Take the first `[ ]` item, from top to bottom, with no blocker and with all dependencies marked `[x]` or `[~]`. A remote branch ending in the item's snake-case slug is an existing claim. Follow the remote branch check in Task Management before claiming any item. If no item qualifies, report what holds each open item and stop.
3. **Claim.** Follow Task Management to create and push the initial commit before other work. Change only the selected item's line in that commit, for example `[-] - [ASTK-<NNN>_nested_loop_dispatch] Nested loop dispatch, [references](./nested-loop-dispatch/spec.md)`.
4. **Implement and verify.** Follow the task-manager workflow and the item's acceptance criteria. Record any newly discovered conflict between the item docs and current code in the item's spec.
5. **Close.** On the same branch, mark the item `[x]` and add an `Evidence:` field with the checks and verification results. Move any documents still needed by later open items and update their links before deleting the closed item's folder.
6. **Report.** Give the item, branch, PR, verification evidence, any unmet criteria, and any items added to the plan.

### Maintaining the plan

- Work on a blocked item only when the prompt names it. For a decision, write the options in its spec, ask the owner, and record the outcome under `Decision`. Define any acceptance criteria that depended on the outcome.
- When a blocker is resolved, remove `**BLOCKED**` from the title and delete the `Blocker:` field. Keep the item in the same position.
- Insert new items in dependency order with their supporting folders. Cancel an item by marking it `[~]` and appending the reason. Keep the item line and follow Task Management for its supporting docs.
- If a completed item no longer meets its acceptance criteria in code, reopen it and restore its folder with a description of the gap. When the plan is complete, remove `docs/plan.md`. Keep this protocol for future plans.

## Backlog management

When there is a backlog, use [docs/backlog.md](./docs/backlog.md). The backlog uses the same item format, markers, IDs, dependency fields, blockers, and `docs/<item-id>/spec.md` folders as the plan.

The backlog is **not** subject to automation:

- Do not run the plan AX prompt against it.
- Do not auto-select the next `[ ]` item.
- Do not treat a remote branch as a claim.
- Do not have the scheduled job assess it against the code.

Work a backlog item only when the operator names it. Then follow Task Management for the branch, checkbox, and supporting docs of that named item. Insert, block, cancel, and reopen backlog items the same way as plan items. When the backlog is empty, remove `docs/backlog.md`. Keep this protocol for future backlogs.
