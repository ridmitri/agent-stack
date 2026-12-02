# Eject the assigned task worktree

Perform only this assigned handoff. Read the supplied task metadata and
repository-provided source-control instructions. This optional operation may
require a worktree manager, Git, a configured Git provider, and an explicitly
selected remote, repository/project, and target. Discover commands from the
available worktree manager's or Git's `--help`; never guess destructive flags
or install tooling. A review request means a pull request or merge request on
the configured Git provider.

## Select the worktree tool

Select one procedure from repository policy and the checkout's actual management
state. Do not choose plain Git merely because a manager-owned checkout also
appears in Git's worktree list.

- **Repository-specified manager:** if repository instructions require a
  worktree manager, use that installed manager's documented commands and
  identity. Do not assume a particular manager or load a companion skill.
- **Plain Git:** only when repository policy permits it and the checkout is not
  managed by an available worktree manager, resolve registration with
  `git worktree list --porcelain`, push the verified branch with
  `git push <verified-remote> <branch>`, and remove the verified absolute
  checkout path with `git worktree remove <path>`. Never use `--force` or a
  branch-deletion option.

Both procedures must satisfy the same identity, ordering, preservation, and
result contracts. Git registration and filesystem checks always apply; manager
registration checks apply when a manager owns the worktree. If the owner or a
safe supported operation cannot be established, stop without mutation.

## Inputs and identity

- Require `projectPath`, `branchName`, `agentWorkingDirectory`,
  `activeTaskDirectory`, and `activeTaskMetadata` from the task context.
- Resolve the canonical project as `$WORKSPACE_PATH/<projectPath>` and keep
  writes inside the caller's workspace. `worktreeName` identifies the actual
  assigned checkout/manager identity; it is not the branch name. Resolve it
  against manager registration and the absolute `agentWorkingDirectory`; never
  infer a path from the name alone.
- If `worktreeName` is absent or null, return a successful no-op without push,
  pull-request or merge-request creation, removal, or metadata patch.
- Otherwise resolve the exact worktree and verify a unique match whose absolute
  path equals `agentWorkingDirectory`, whose branch equals `branchName`, and
  which is separate from the canonical project. Stop on mismatch or an active
  agent/process using the checkout. Run removal from the canonical project,
  never from the directory being removed.

## Required order

1. Inspect complete worktree state, including staged, unstaged, untracked, and
   conflicted files. Stop if it contains uncommitted changes. Never commit,
   stash, reset, discard, force removal, or delete files to make it clean.
2. Verify task artifacts and metadata are preserved outside the worktree. If
   they are inside it, copy them to the canonical project's `.work/<taskName>/`
   before removal and verify the copies. Never overwrite differing artifacts;
   report a conflict instead. Keep live metadata and workflow evidence outside
   the checkout before removal. Do not edit task fields or workflow state.
3. Resolve the intended GitLab remote and project from supplied task/repository
   configuration. Push `branchName` using the selected manager or Git and verify
   the remote branch points to the task branch's current commit. Stop on a
   rejected push, ambiguous remote, or mismatch; never force push.
4. Use an available public GitLab CLI/API client, discovered through its help,
   to find an open merge request from this branch or create one if none exists.
   Verify its URL, source branch, project, configured target branch and that the
   remote contains the task commit. Use `main` only when repository/task policy
   explicitly defines that target. Do not merge or delete either branch. If
   GitLab access or a target cannot be established, stop before removing
   anything.
5. Recheck cleanliness, identity, artifact preservation, and remote evidence
   immediately before removal. Remove only the assigned worktree through the
   selected manager or Git operation. Confirm its registration and checkout
   directory are gone; inspect any surviving state and use only documented
   cleanup operations. Stop if safe cleanup cannot be established; do not use
   recursive deletion or force flags. Verify the local and remote branches,
   pull request, and task artifacts remain available.
6. Return the metadata patch and evidence below. Only successful removal permits
   removal of `worktreeName`; failure retains recoverable identity. The
   orchestrator applies the patch and updates record status.

## Result and recovery

Return success or failure and each completed stage, including original worktree
name, path and branch; pushed commit, provider, repository/project, and remote
branch; pull-request URL and verified source/target branches and
repositories/projects; selected tool and registration/filesystem removal
evidence; preserved artifact paths; and any incomplete action. Persist enough
evidence in the caller's result to recover an interrupted workflow without
repeating an operation whose outcome cannot be established.

For success, return a task-metadata patch that:

- Removes `worktreeName` and fields specific only to the removed worktree; do not
  remove unrelated task fields.
- Retains `branchName` unchanged.
- Sets `agentWorkingDirectory` to the canonical project resolved from
  `projectPath`.
- Sets `activeTaskDirectory` and `activeTaskMetadata` to verified preserved
  locations when relocation was necessary.

For failure, report the exact stage and surviving state. Do not claim a removed
worktree still exists, clear its identity prematurely, repeat unknown operations,
recreate a checkout, or continue to another workflow record. A caller recovering
a completed removal can apply the saved patch without using the deleted path.
