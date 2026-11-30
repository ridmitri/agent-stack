---
name: glab-mr
description: gitlab cli skill to open merge request
---

Use glab cli command to create merge request.

## Setup

### Identify branch

- Load the `but` skill fully and complete its Mandatory Workspace Preflight.
- Use `but status -fv` to identify the logical task branch and verify that it is not the target branch.
- Stop and hand control to the user on conflicts, resolution mode, incompatible stacks, unsafe update, or branch mismatch. Do not attempt recovery.

### Confirm current target state

The GitButler preflight must update applied branches onto the current target branch before publication. Do not run a separate raw Git pull or rebase.

If preflight or a later GitButler operation reports a conflict, stop without opening the merge request. Do not resolve, apply/unapply, move stacks, undo, discard, or rewrite history.

### Identify changes

IMPORTANT: All changes must pushed before opening a merge request.

- if you're working on a task and there are files spec.md and report.md provided, scan through them and prepare summary. 
  - else analyze `but diff` for the intended task branch and infer what changed

## Merge request description

Use .gitlab/merge_request_templates if it is available. In the template find the `%{description}` or similar anchor and fill it the the Description Content.

If the repository does not have a template, directly put Description Content as is.

### Description Content

Use the following structure:

```markdown
## 🎯 Goal
[1-2 sentences explaining the goal of the change]

## 🧠 Key Decisions
* [Key decision or trade-off #1]
* [Key decision or trade-off #2]

## 🚀 Visible Changes & Impact
* [Visible change or behavioral impact #1]
```

## Operating guide

Because `glab mr create` does not support a `--description-file` flag and has formatting issues when passing newlines via strings directly, the most robust way to create the merge request is to write your description to a temporary file, and use command substitution with `cat` to pass it to the `-d` flag.

mr_description.md artifact must be created in the task folder.

```bash
# 1. Write your description to a file
cat << 'EOF' > mr_description.md
## 🎯 Goal
...
EOF

# 2. Open the merge request, do not insert JIRA task ID or any other task ID in the title
glab mr create --title "your title" -d "$(cat mr_description.md)" --remove-source-branch -y
```

## Verification

- local branch and remote branch are in sync
- merge mr_description.md file in the task folder is updated
