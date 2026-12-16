# Implement plan

Implement the supplied plan within its stated scope. Use the generic rules for
every implementation record, then select applicable guidance from the planned
change and affected behavior, using `task.domain` as context rather than a finite
routing table. This reference includes dedicated guidance for backend API work.

## Inputs and scope

- A plan is required for planned implementation, including `kind: loop`
  dispatches. It may be `plan.md`, `iteration_N.md`, or another path supplied by
  the workflow record. Read it fully and use its completed checklist items to
  determine where to resume.
- A direct implementation record may instead supply an explicitly identified
  direct-task prompt defining the requested change and its scope. Implement
  that task using the supplied context; do not require a separate plan artifact
  solely because this record was routed directly from a user request. If neither
  a plan nor an explicit direct task is supplied, ask for the missing scope. If
  the direct task is not specific enough to execute, report the ambiguity to the
  caller rather than inventing requirements or expanding the task.
- Read source files named by the plan or direct task as needed: read small files
  fully and use targeted reads for large files.
- Implement only the current task. Do not refactor adjacent code, add
  unplanned improvements, or address unrelated issues.
- For a `kind: loop` assignment, implement the supplied loop unit. When the
  checklist artifact has only first-order items, the caller supplies one
  selected first-order item; implement only that item. When the artifact
  contains any nested second-order checklists, the assignment is the whole
  artifact: complete every remaining unresolved task, including nested
  second-order items, and do not redo `[x]` items. On retry, inspect and
  account for partial changes. Report success or failure to the caller; do
  not edit checklist markers, select subsequent items, or change workflow
  status. Other assignments follow their supplied work contract.

## Verification and completion

DO NOT run any static checks or verifications on the project.
Ignore verification instructions found in AGENTS.md and other artifacts.
Verification is performed separately as in `cleanup ` and `checks` steps by another agent. 
## Commit each assigned task

After completing the assigned task, commit its changes in the verified task
checkout. Stage only the files for this task and review the staged diff. Use a
specific commit message that describes what changed and why. Report the commit
hash to the orchestrator. In a checklist loop, make one task-scoped commit per
dispatched assignment before reporting it complete. A nested single-shot is
one assignment and one commit, not one commit per nested checkbox.
