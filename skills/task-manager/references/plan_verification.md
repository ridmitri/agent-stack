# Bounded plan verification

Use this worker contract for a workflow record with `kind: checks`. The
orchestrator reserves attempts, increments `count`, handles retries and owns
workflow status. Work on one reserved attempt only; never edit metadata or
advance the counter.

## Inputs and outputs

Read `subagent.md` and every ordered input. Separate problem descriptions from
action items or instructions wherever they occur; the action artifact can be a
plan or another supplied document. Read task support materials referenced by the
inputs. If a required input is missing, return `blocked` and identify its path.

Check that the action items resolve the problem and cover its constraints,
examples, scope, consistency, necessary evidence, product-impacting decisions
and relevant edge cases. Keep the work within the original request. Correct
technical discrepancies such as broken references and inconsistent names in
declared outputs. Resolve blockers in scope with the simplest conventional
approach. For decisions with product impact, choose a simple, conservative
resolution within the original scope. Record edge cases for follow-up instead
of adding substantial workaround scope.

Append a section to the declared task-local `plan_decisions.md`; do not replace
existing entries or human edits. Identify the section with both the workflow
record ID and supplied attempt ID. Log every technical finding and decision
with evidence, classification (`technical`, `decision`, `blocker`, or `edge
case`), affected artifact, disposition, and unresolved work. Include an explicit
no-findings entry when nothing needs recording.

## Result

Return exactly one structured result for the supplied attempt:

```yaml
attemptId: <reserved attempt ID>
result: completed | continue | blocked
findings: []
resolved: []
unresolved: []
evidence: []
```

Use `completed` only after all required gaps and in-scope blockers are resolved.
Use `continue` when safe corrections are made but another verification pass is
needed. Use `blocked` only when a required input, external prerequisite or
out-of-scope human decision prevents safe progress. Include concrete evidence,
changes already made, remaining gaps and a safe next action in the result and
log. Never claim completion when the decisions log entry is absent.

## Legacy interview records

The remainder of this file retains the former `interview.md` contract for saved
`kind: interview` records. When the orchestrator resolves a legacy support path
to this file, follow that legacy contract and result shape, not the `kind:
checks` contract above.

---

# Conservative plan sanity check (legacy `kind: interview`)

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
