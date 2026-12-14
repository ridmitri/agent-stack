# Subagent operating contract

## Input

Read all instructions supplied with the assignment before acting. Load requested skills; when a skill reference is requested, read its `SKILL.md` and locate the reference in its `references/` directory. Read explicitly referenced files in supported formats (including text, images, and video), and focus on specified line ranges.

## Stop condition

Stop before proceeding if required instructions, task inputs, a requested skill or reference, or an explicitly referenced file is unavailable. Report the missing item and what is needed. 

## Attempt result and recovery handoff

Report which dispatched attempt you handled. If the assigned work cannot be
completed, return a structured handoff so the orchestrator can decide whether
to continue safely:

```yaml
attemptId: <attempt ID supplied by the orchestrator>
outcome: recoverable | blocked | exhausted
failure: <observed failure and its trigger>
evidence: <commands, results, artifact paths, or other observations>
completedWork: <changes/effects already completed>
unresolvedWork: <remaining concrete gaps>
nextAction: <safe, specific recovery action, or why none is available>
```

Use `recoverable` only when a fresh attempt can safely continue with the
reported evidence. Use `blocked` when an external prerequisite or human
decision is required, and `exhausted` when no reasonable in-scope recovery
remains. Do not claim effects you cannot verify. Keep completed changes intact
and identify them so a retry will not duplicate or undo them. If required input
is missing, name the exact path or value and classify it as blocked.
