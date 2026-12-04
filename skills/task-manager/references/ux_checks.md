# UX checks 

Use playwright-cli to perform checks in the browser.

## Input

- Manual testing artifact, e.g. `testing.md`, `testing_N.md` for ordered iteration.
- optional: task metadata file with `testUrl` field.

## Operating guidelines

Check task metadata file and make sure `testUrl` is accessible.
If the url is not accessible, use project setup instructions to spin up a dev server and access the dev app url. If it is still not accessible, stop and report failure.

## Persist verification for replay

After successful interactive verification:

- Collect the Playwright code corresponding to the successfully executed user journeys.
- Consolidate it into a replayable script within the task artifacts.
- Preserve the required initial application state, interactions, assertions and evidence collection.
- Exclude exploratory actions, unsuccessful attempts and debugging operations.
- Execute the generated script to confirm that it reproduces the successful verification.

During subsequent implementation or code review iterations that do not intentionally change application behaviour, execute the existing verification script instead of repeating interactive verification.

Do not modify verification expectations merely to accommodate implementation changes.

Resume interactive verification only when replay fails, the expected behaviour changes, or the existing evidence is insufficient.
