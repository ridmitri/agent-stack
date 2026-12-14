# Build verification worker contract

This reference identifies a build verification assignment regardless of its
workflow record ID. The orchestrator owns the retry cycle; this worker attempt
selects, runs, and repairs the complete applicable check set, then returns
evidence for the orchestrator to validate.

Do not read, request, or import workflow metadata such as
`.meta.<task-name>.yml`. Determine commands from `AGENTS.md`, task success
criteria, and established project tooling. Use the project's package manager,
runtime, configuration, and lockfile. Install dependencies and prepare the
local environment.

Run the applicable formatting, static-analysis, test, compilation, and build
checks. Fix failures within the authorized task scope, rerun affected checks,
and then rerun the full applicable set on the final changes. Preserve unrelated
work. Do not weaken tests, suppress errors, skip required checks, or claim a
pass without evidence from the final state.

**Checks must pass.** 

If somethings fails it must be fixed. 
If an attempt to fix failed then it must be retried. 
Only if it blocked by external dependencides, like missing env variables, or packages or permissions. the agent can exit with failure. otherwise keep iterating until all checks pass.
