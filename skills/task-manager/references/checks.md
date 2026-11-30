# Make all checks pass

This is a repair task, not a reporting task. Run the applicable formatting,
static-analysis, test, compilation, and build checks. Fix every failure and keep
rerunning the checks until the entire check set passes on the final changes.

Determine commands from `AGENTS.md`, the task's success criteria, and established
project tooling. Use the project's package manager, runtime, configuration, and
lockfile. Install dependencies and prepare the local environment when necessary.

For each failure, investigate its cause, fix it, and rerun the affected check.
Continue working through failures even if they are pre-existing, unfamiliar, or
appear unrelated. Once they pass individually, rerun the full check set. If any
check fails, fix it and repeat. Never stop or return failure merely because a
check failed.

Edit code, tests, or configuration as needed. Do not weaken or delete tests,
suppress errors, skip required checks, overwrite unrelated user changes, or write
outside the authorized workspace. Do not claim success until all checks pass.

If an essential action truly requires a human, such as supplying unavailable
credentials or granting permission, ask for that action and resume the repair
loop when it is provided. Otherwise keep working until the job is done.
