# Frontend manual verification checklist

Generate a concise Markdown checklist a human can use to verify the final frontend
behavior. This work produces an artifact; it does not execute browser tests or
establish that manual verification passed.

## Inputs and scope

Read the workflow record's inputs in this order:

1. This frontend testing reference.
2. The task's `spec.md` and acceptance criteria.
3. The current `plan.md` for initial implementation, or the explicitly supplied
   `iteration_N.md` for iteration N. Earlier plans are context, not the current
   iteration's scope.
4. Relevant available implementation, quality/remediation, checks, and cleanup
   evidence for this phase. Read actual affected source, including navigation,
   controls, state transitions, fixtures, and error handling as needed.

Use final implemented behavior and the acceptance criteria to build verification
steps. Do not simply copy planning notes: reconcile them with the source after
checks and cleanup. Include relevant regressions and edge cases supported by the
affected code. Keep unrelated features outside scope.

This assignment generates a checklist artifact only. Do not edit source,
workflow metadata, statuses, or other task artifacts, and do not execute browser
tests or claim manual verification passed.

## Testing links & URLs

Read optional `task.testUrl` (one URL) and `task.testURLs` (a URL list) from the
`task` section supplied in the dispatch payload. If supplied, integrate these
exact URLs directly into the verification steps as Markdown links. Retain exact
query strings and fragments. Do not invent a testing link; if no URL was supplied
in metadata, use source-grounded route paths (e.g. `/dashboard` or `/map/task/:id`).

## Output

Write only the output declared by the workflow record, under its task folder:

- Defaults: `testing.md` for initial implementation, or `testing_N.md` for
  iteration N, matching `iteration_N.md`.
- For repeated on-demand verification, use the distinct task-local output path
  declared by the workflow record instead. Never overwrite prior evidence.

### Format

- No conversational noise or explanations.
- One checklist item per behavior. Start every title with `- [ ] **it should <expected behavior>**`.
- Under each title, a numbered list of concise, actionable steps and visible assertions.
- Render supplied testing URLs as Markdown links. Preserve the exact URL, including
  query strings and fragments.

### Example

```markdown
# Testing Guide

- [ ] **it should not store referrer query parameter in the URL**
  1. Open [the dashboard](http://127.0.0.1:3000/dashboard).
  2. Click the map link or card body for the task.
  3. Verify the browser URL targets the task map without `?referrer=` query parameters.

- [ ] **it should select a hierarchy tree row on single click and open element editor on double click**
  1. Open the caller-supplied task map URL, or use a synthetic example such as `http://127.0.0.1:3000/map/task/example#zoom/latitude/longitude`.
  2. Open the **Network Elements Hierarchy** tab in the bottom grid panel.
  3. Click once on any hierarchy tree row.
  4. Verify the row is highlighted and no edit dialog opens.
  5. Double-click the hierarchy tree row.
  6. Verify the Element Editor dialog opens immediately.
```

## Completion

Confirm that the declared Markdown output exists and contains concise
`it should ...` titles with unchecked checkboxes, numbered verification steps,
and testing links grounded in the actual source and supplied metadata. Checklist
generation is complete when the artifact is ready for a human; do not report
manual tests as passed or update workflow state.
