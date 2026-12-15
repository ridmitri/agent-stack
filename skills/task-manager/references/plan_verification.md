# Plan verification

Review the plan and specification in one assignment before implementation.
Read the ordered inputs and referenced task materials. The orchestrator owns
workflow metadata and applies the result for the supplied attempt ID.

## Review and update

Check that the plan covers the specification's requirements, constraints,
examples, and relevant edge cases. Verify assumptions, references, and
dependencies against the available evidence. Classify each finding by the
action it requires.

- **Correctable discrepancy.** Fix gaps, inconsistencies, and technical errors
  in the plan and update the specification wherever the same correction applies.
  Keep the original requirements and scope.
- **Operator blocker.** Identify product decisions and environment prerequisites
  that require a human operator. Identify every plan item that depends on their
  resolution, including indirect dependencies.

After identifying both groups, apply the corrections and keep only actionable
items in the active implementation checklist. Move blocked items and their
dependent work into the declared task-local follow-up artifact. For each
blocker, record the affected requirement, the removed work, the evidence, and
the decision or environment change needed from the operator. Preserve prior
entries and operator edits. Write the follow-up before removing its items from
the plan. Create the follow-up only when there are operator blockers. If every
item is blocked, leave a note in the plan that points to the follow-up in place
of an actionable checklist.

Append an entry to `plan_decisions.md` under the workflow record ID and attempt
ID. Record the findings, evidence, and changes made, and reference the follow-up
artifact when applicable. Record explicitly when there are no findings.

## Result

Return one result for the supplied attempt.

```yaml
attemptId: <reserved attempt ID>
result: completed | blocked
actionable: [] # Remaining checklist items that still need implementation
followUp: null # Task-local artifact path when operator blockers were moved
evidence: []
```

Use `completed` once the artifacts reflect the review, including when some or
all items were moved to the follow-up. Use `blocked` when verification itself
cannot be completed, such as when a required input is missing. In that case,
report the missing input or prerequisite, any partial changes, and what is
needed to finish.
