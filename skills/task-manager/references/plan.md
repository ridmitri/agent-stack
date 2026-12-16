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
implementation checklist.

Reuse the loop-contract definitions of first-order vs nested second-order
items from `orchestrator.md` and `loop.md`. A first-order item is a top-level
`- [ ]` / `[-]` / `[x]` line. A nested second-order checklist is child lines
that themselves use those checkbox markers. Nested non-checkbox detail is
not a second-order checklist.

Before emitting a first-order checklist, count the coherent work entries
(the `- [ ] **Task:**` items that would otherwise be first-order) and the
unique files those entries would change. If there are at most 5 entries and
at most 10 unique files, emit one first-order `- [ ] **Task:**` and preserve
the grouped entries as nested second-order `- [ ]` checklists under it. If
either bound is exceeded, keep separate first-order items.

## Output

Write only the plan file declared by the workflow, using `plan.md` by default.
Preserve the supplied requirements and existing task decisions. Do not edit
source files, workflow metadata, or other artifacts while planning.
