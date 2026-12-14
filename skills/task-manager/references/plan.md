# Build an implementation plan

Create `plan.md` from the task specification and relevant source. Inspect the
repository directly. Use `research.md` or other task artifacts when provided.
Ask for clarification only when the goal or scope cannot be acted on safely.
Write a plan, not code.

## Plan

Keep the plan concise and include:

- A short summary of the requested outcome.
- Relevant files or components and existing patterns to follow.
- One ordered checklist of implementation tasks using `- [ ] **Task:**`.
  Make each item concrete, keep dependencies in order, and include acceptance
  criteria for completed behavior.
- Blocking questions only when implementation depends on an unresolved choice.

Use absolute paths for affected files. Group work into coherent tasks rather
than one item per file. Keep verification and unrelated cleanup out of the
implementation checklist. The implementation loop handles one item at a time.
Each completed task receives its own detailed commit.

## Output

Write only the plan file declared by the workflow, using `plan.md` by default.
Preserve the supplied requirements and existing task decisions. Do not edit
source files, workflow metadata, or other artifacts while planning.
