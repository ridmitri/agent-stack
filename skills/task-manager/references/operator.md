# Task operator

Use this guide for interactive requests on a saved task. Apply changes and run
steps through `orchestrator.md`.

## Identify the request

- Resolve the task and record from the request and saved workflow. Ask only
  when the target or action is ambiguous.
- Accept ordinary wording.
  - “Retry the build check” requests a named run.
  - “Mark the build check done” requests a status change.
  - “Stop at manual testing” requests a stop at that record.
- If asked what to do next, summarize the state and offer options grounded in
  the workflow. Wait for the choice before adding optional work.

## Request input from the human operator

1. The orchestrator gives the operator the task and record, resolved inputs,
   required action, and where to record the result. Identify any dependent work
   waiting on that result.
2. Collect the decision or evidence for the record.
   - **Quality review.** Record accept, reject, or defer for each item needing
     a decision. Capture the chosen path and any edits in the assessment.
   - **Manual testing.** Present the prepared artifacts and supplied URLs
     together. Record observed results in the declared Markdown or as comments
     in the testing script.
   - **Grilling.** Use `grillme.md` with the relevant spec or plan. Record agreed
     findings in the declared output.
3. The operator provides the decision or evidence. The orchestrator saves it in
   task metadata or the declared artifact and applies the operator's instruction
   to update state or resume.
4. Close task - move the task folder to the sibling `./main` folder
