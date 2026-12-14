# Build verification worker contract

This reference identifies a build verification assignment regardless of its
workflow record ID. The orchestrator owns the retry cycle; this worker attempt
selects, runs, and repairs the complete applicable check set, then returns
evidence for the orchestrator to validate.

Do not read, request, or import workflow metadata such as
`.meta.<task-name>.yml`. Determine commands from `AGENTS.md`, task success
criteria, and established project tooling. Use the project's package manager,
runtime, configuration, and lockfile. Install dependencies and prepare the
local environment when necessary.

Run the applicable formatting, static-analysis, test, compilation, and build
checks. Fix failures within the authorized task scope, rerun affected checks,
and then rerun the full applicable set on the final changes. Preserve unrelated
work. Do not weaken tests, suppress errors, skip required checks, or claim a
pass without evidence from the final state.

Return one structured result for this attempt:

```yaml
attemptId: <attempt ID supplied by orchestrator>
outcome: passed | recoverable | blocked
failure: <observed failure and its trigger, when not passed>
checks:
  - command: <exact command>
    outcome: passed | failed | unavailable
    evidence: <summary or artifact path>
changes: <files and fixes made during this attempt>
completedWork: <checks completed and repairs applied>
unresolvedWork: <remaining failed checks or unavailable prerequisites>
nextAction: <specific safe repair, rerun, or prerequisite needed>
```

Use `passed` only when the full applicable check set passes on the final state.
Use `recoverable` when checks still fail after this attempt's fixes and another
repair/recheck attempt can continue from the reported evidence. Do not use it
just to report a failure without investigating and fixing what this attempt
can. Use `blocked` only when an external prerequisite prevents a check from
running, such as unavailable credentials, an unavailable required service, or
an unavailable permission. Name the exact prerequisite and the check it blocks.
An unavailable prerequisite is distinct from a failing check. For `recoverable`
and `blocked`, also return the shared recovery handoff fields: `completedWork`,
`unresolvedWork`, and `nextAction`. Do not return a terminal failure result.

# Make all checks pass

Within this attempt, investigate each failure, repair what is in scope, and rerun
affected checks. Then rerun the full set. If checks still fail, return
`recoverable` with the remaining failures and safe next action so the
orchestrator can start another repair/recheck attempt. Do not keep the workflow
record active inside one worker attempt.

Do not weaken or delete tests, suppress errors, skip required checks, overwrite
unrelated user changes, or write outside the authorized workspace. If an
essential action needs unavailable credentials, a required service, or
permission, return `blocked` and name the prerequisite. Resume when it is
available; do not claim a pass.
