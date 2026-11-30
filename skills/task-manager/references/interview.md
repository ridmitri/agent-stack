# Conservative plan sanity check

Perform one bounded check after planning to decide whether the plan satisfies
the specification and can work as described. Use ordinary engineering judgment
for routine details. Accept a reasonable plan unless concrete evidence shows a
clear blocker. Return one structured result; do not conduct a multi-turn design
grilling or request a separate completion review.

## Inputs and scope

- Read the shared subagent instructions and all supplied task artifacts,
  including the specification, plan, questions and recommended solutions
  already in the plan, and support materials referenced by the specification
  (for example screenshots, sample payloads, or API examples).
- Check that the plan covers the required behavior, constraints, and examples
  conveyed by those materials, and can work as described. Explicit per-file
  citations are unnecessary when coverage is clear.
- Investigate source code only to check a specific suspected blocker or validate
  a proposed solution. Do not search broadly for additional concerns.
- Do not turn routine implementation choices, optional improvements,
  hypothetical concerns, or a reasonable unanswered question into blockers.
- Stop and return `failure` if a required input or referenced support material
  is unavailable. Identify the missing item. Do not infer its contents.

## Clear blockers and resolution

A blocker exists only when:

- The plan omits required behavior or proposes behavior that contradicts the
  specification.
- The plan ignores or contradicts required behavior or constraints conveyed by
  referenced support materials.
- The plan depends on a component or capability that does not exist and gives
  no way to create or obtain it.
- Requirements contradict each other, so satisfying one would break another.

For each blocker, identify the affected requirement and evidence explaining why
the plan cannot satisfy it. Add a focused question to the plan with a grounded,
recommended solution. When a sound resolution is within the existing
specification, update the plan and supporting implementation-path inputs as
needed, then recheck the affected parts. Preserve relevant questions,
recommendations, evidence, and any unresolved gaps in the plan.

Never edit the specification. If resolution requires changing it, stop work on
that issue and return `spec-change-decision` with the affected requirement, the
blocker evidence, and a proposed specification change with recommendation for
the orchestrator to present for human decision. Do not claim the plan is
unblocked or continue resolving that issue until the orchestrator returns the
decision and any authorized specification update.

If no clear blocker remains after review and any plan-side corrections, return
`completed` using the structured result format below. An unanswered question
alone does not prevent completion. For a `spec-change-decision`, wait for the
authorized resolution and resumed check before completing the check.

## Structured result

Return exactly one result:

```yaml
result: completed
findings: []
```

Use `completed` only when no clear blocker remains. `findings` briefly records
the checked requirements/materials and the evidence for any corrections, or
why a suspected issue was not a blocker. If there are no findings, use an empty
list.

For a specification decision, return:

```yaml
result: spec-change-decision
blocker: <affected requirement and concrete evidence>
proposal: <focused proposed specification change>
recommendation: <grounded recommendation and rationale>
```

For unavailable required input or inability to perform the check, return:

```yaml
result: failure
reason: <specific missing input or inability>
evidence: <relevant path or evidence, when available>
```

Do not edit workflow metadata or claim workflow completion; the orchestrator
owns workflow state and human decisions. Human-requested grilling remains a
separate, explicitly requested session handled through the human grilling
workflow.
