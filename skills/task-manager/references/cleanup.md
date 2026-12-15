# Task Cleanup

You are picking up a task from a previous session. Apply these instructions to the affected frontend, backend, infrastructure, data-processing, or other code, using the project's languages, frameworks, and tooling.

## Remove redundant unit tests

Check the current branch for newly added unit tests. Your goal is to reduce the number of tests to a minimum.

Strategy to separate useful tests:

1. Identify only tests added by the current feature branch.
   - Inspect branch diff against base.
   - Do not touch unrelated historical tests unless the branch changed them.
2. Classify each test by value.
   - Across all layers, keep tests that protect data transformations, state transitions, filtering logic, or other behavior not covered elsewhere.
   - Preserve tests when their value or equivalent coverage is uncertain, including tests of user-facing components and service integrations.
3. Edit only test files.
   - No production refactors.
   - No snapshot updates unless unavoidable.
   - Keep diffs small and easy to review.
4. Verify after pruning.
   - Run the affected tests directly.
   - Run the project's applicable lint or static-analysis checks on edited tests.
   - Run type checking or compilation where applicable if imports or test helpers changed.

## Remove Comments

Remove only comments that are clearly agent-added narration of the code or low-information justifications of an implementation decision.

## Remove Dead Code

1. Identify unused functions or other code in any affected layer. Trace production entry points, callers, exports, configuration, and dynamic or framework uses before deleting a candidate.
2. Test-only use is not production use - function/class/object that is only used by a test runner is dead and must be removed.
3. Preserve public APIs, side effects, and candidates whose production reachability is uncertain. Remove only confirmed dead code and directly obsolete tests.
