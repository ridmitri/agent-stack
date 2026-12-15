# Bounded plan verification

Use this worker contract for a workflow record with `kind: checks`. The
orchestrator reserves attempts, increments `count`, handles retries and owns
workflow status. Work on one reserved attempt only; never edit metadata or
advance the counter.

## Inputs and outputs

Read every ordered input. Separate problem descriptions from
action items or instructions wherever they occur; the action artifact can be a
plan or another supplied document. Read task support materials referenced by the
inputs. If a required input is missing, return `blocked` and identify its path.

Check that the action items resolve the problem and cover its constraints,
examples, scope, consistency, necessary evidence, product-impacting decisions
and relevant edge cases. Keep the work within the original request. Correct
technical discrepancies such as broken references and inconsistent names in
declared outputs. Resolve blockers in scope with the simplest conventional
approach. For decisions with product impact, choose a simple, conservative
resolution within the original scope. Keep the specification requirements intact. Record edge cases for follow-up instead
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
