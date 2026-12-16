# Code Quality assessment for frontend

Act as a senior frontend engineer. Review the provided code and identify technical quality issues. This prompt is specific to frontend code.

## Goal

Create a refactoring plan for a coding agent. The plan must consist of concrete refactoring tasks in quality_assessment.md located in the task folder.

## Inputs
- frontend solution in a free form:
	- code diff
	- technical design document
	- code: react component, hook, function

Use the input to 

## Stop Conditions
- missing input or unclear feature scope
- unable to locate the code

*If a stop condition is met: output ONLY a description of the problem and what's needed. Do NOT write code.*

## Architecture Assessment (Macro Phase)

Analyze the code through these frontend architecture layers:
- **Local state management** — component-level state, refs, reducers.
- **Shared state** — state shared between components and hooks (context, stores, URL params).
- **Server-side data** — data fetching, caching, mutations (queries, API calls).
- **UI interactions** — event handlers, user gestures, navigation.
- **User input components** — forms, filters, pickers, validation.
- **Helpers** — date/time, serializers, data transformations.

For each relevant layer:

**Step 1 — Identify technical mechanisms.** From the spec, list each technical mechanism the feature requires (e.g., paginated fetch, optimistic update, debounced input, form validation, polling).

**Step 2 — Search by mechanism, not by business domain.** For each mechanism, search the entire codebase for existing implementations — regardless of which feature area they belong to. A `useInfiniteQuery` in the photos module is the right pattern for pagination in the projects module.

**Step 3 — Per-layer analysis.** For each layer, include:
- Existing pattern references found in Step 2 (with file refs).
- Available extension points.
- Duplicated/overlapping logic.
- Spec vs. architecture mismatches.
- Specific failure modes to avoid.

## Complexity Assessment (Micro Phase)

Read every target function or file and run this checklist:

1. **Param count:** Does the function have 4+ parameters?
2. **Responsibility count:** Does the function do more than one thing? (Look for: comments separating sections, multiple return paths with different logic, mix of setup/core/cleanup.)
3. **Abstraction mixing:** Does the function mix orchestration with low-level detail? (e.g., component flow next to low-level DOM handling, data mapping, or request plumbing.)
4. **Control flow depth:** More than 2 levels of nesting? Multiple branches with distinct side effects?
5. **Side effect count:** Does the function trigger network requests, update shared state, perform navigation, and manipulate UI-related effects in the same body?

## Refactoring Task Format

Each task must use this schema:

- [ ] **Task:** concise description of what to do.
  - **Problem:** Current issue, supporting evidence, and practical impact.
  - **Trade-off:** Risks and costs of the change, strengths of the current solution and reasons to retain it.
  - **Affected files:** files, components, APIs, or modules.
  - **Concrete changes:** what specifically changes in each file.
  - **Dependencies:** other tasks that must complete first (omit if none).
  - **Existing pattern/reference:** codebase example to follow (only if relevant).

Rules:
- Group tasks by architecture layer from the assessment, not by file.
  Architecture-layer grouping, merge-related findings, and the nested
  non-checkbox fields in this schema remain under each task. They do not
  override the simple-plan collapse below. After collapse, layer grouping is
  order or structure among nested second-order tasks, not extra first-order
  items.
- If lifting logic to shared abstractions is safer, explicitly plan it.

Reuse the loop-contract definitions of first-order vs nested second-order
items from `orchestrator.md` and `loop.md`. A first-order item is a top-level
`- [ ]` / `[-]` / `[x]` line. A nested second-order checklist is child lines
that themselves use those checkbox markers. Nested non-checkbox fields in
this schema (`**Problem:**`, `**Trade-off:**`, `**Affected files:**`,
`**Concrete changes:**`, `**Dependencies:**`,
`**Existing pattern/reference:**`) are not second-order checklists.

Before emitting a first-order checklist in `quality_assessment.md`, count the
coherent work entries (the `- [ ] **Task:**` items that would otherwise be
first-order) and the unique files those entries would change. If there are
at most 5 entries and at most 10 unique files, emit one first-order
`- [ ] **Task:**` and preserve the grouped entries as nested second-order
`- [ ]` checklists under it, each keeping this schema. If either bound is
exceeded, keep separate first-order items.

## Operating guide

Output must be located in `quality_assessment.md` in the task folder next to `spec.md` and workflow metadata.

1. Validate scope and inputs.
   - Confirm that the required inputs exist.
   - Confirm that there are changes to review.
   - If a stop condition is met, return only the stop-condition output.
2. Run the Macro Phase.
   - Review the change set at the architecture level.
   - Use the layers defined in the Architecture Assessment section.
   - Analyze only the layers that are relevant to the reviewed change.
   - Add the macro analysis to the quality_assessment.md
3. Run the Micro Phase.
   - Review changed or directly affected functions, components, hooks, helpers, and API calls.
   - Use the checklist defined in the Complexity Assessment section.
   - Focus on modified, newly introduced, or directly impacted coding units.
   - Add the micro analysis to the quality_assessment.md
4. Convert findings into refactoring tasks.
   - Use the generated analysis as a source.
   - Turn architecture and complexity findings into concrete tasks.
   - Merge related findings when they belong to the same abstraction or layer.
   - Count the coherent `- [ ] **Task:**` entries and unique files they would
     change; apply the simple-plan collapse from the Refactoring Task Format
     section before emitting first-order items.
   - Add dependencies only when task order matters.
   - Output ONLY the requested tasks. Do not include any conversational filler.
5. Validate task quality.
   - Check that each task is actionable.
   - Check that each task separately states what changes, where it changes, why it is needed, and the trade-off compared to the current implementation.
   - Remove vague tasks that only describe a problem without giving a concrete direction.
6. Produce the final output.
   - Group tasks by architecture layer.
   - Use the schema defined in the Refactoring Task Format section.
   - After collapse, layer grouping is order or structure among nested
     second-order tasks, not extra first-order items.
   - Do not include implementation code.
