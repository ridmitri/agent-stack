---
name: glab-review
description: gitlab cli skill to fetch merge requsts comments and fix them
---

Use glab cli command to fetch merge request comments

## Setup

Before source edits, load `but`, complete its Mandatory Workspace Preflight, and
identify the task branch. Stop without recovery on conflicts, resolution mode,
incompatible stacks, unsafe updates, or branch mismatch.

### Identify MR

- if you are provided with the link to the merge request - use it
- if you are provided with the repository/project AND a branch name - use `glab` cli to to search for the merge request
- If you can not reliably identify the MR and fetch comments, STOP and report your problem.

## Guidelines

- identify comments by peers and distinguish them from the bot Pebble Code Review
- be critical regarding the comments by Pebble Code Review
  - you're allowed to push back if they do not bring value
- identify action ponts by comments, 
	-	consider that some comments might introduce several actions, 
	-	and other way around, multiple comments can be addressed by single action
- dump all comments with authors in the mr_comments.md in the task folder
- create a review_iteration_N.md file with mr_comments.md as input and use it as plan for iteration

## Implement the review iteration

- Validate comments against the code; record rationale for rejected actions.
- Implement accepted actions from `review_iteration_N.md`; check off each one.
- Run targeted checks per action, then relevant tests, lint, and typecheck.
- Update `report.md`; inspect scope with `but diff`.
- Leave changes local unless publication was explicit; then commit only review
  changes and run `but push <branch>`.

## Verification

- accepted actions checked off; rejected actions justified
- relevant checks pass
- `mr_comments.md`, `review_iteration_N.md`, and `report.md` updated
- if publication was requested, task branch is pushed and in sync
