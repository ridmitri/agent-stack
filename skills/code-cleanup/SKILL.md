---
name: code-cleanup
description: Clean up code by removing obvious agent slop, demonstrably redundant tests, and confirmed dead code while preserving meaningful comments, regression coverage, and uncertain production code. Use when asked to perform code cleanup; do not select for requests merely to create, edit, or discuss this skill.
allow_implicit_invocation: true
---

# Code cleanup

Perform only the cleanup actions requested. The goal is to remove low-value code without weakening behavior guarantees or making unsupported assumptions. Treat uncertainty as a reason to retain and report a candidate, not as permission to delete it.

## Establish scope and evidence

1. Resolve the repository, its applicable `AGENTS.md` instructions, the requested action or actions, task context, and output contract before editing. Ask for clarification if the executable scope or comparison base is ambiguous.
2. For branch cleanup, establish the intended base and inspect the task/branch changes, including relevant uncommitted work. In a GitButler workspace use `but status -fv` and `but diff`; otherwise use read-only Git status/diff. Do not assume `main`, a clean worktree, or that the whole repository is in scope. Explicit file/domain cleanup may follow references beyond those directories to prove reachability, but does not authorize unrelated edits.
3. Record baseline results for relevant checks before edits where practical. Keep generated/vendor code and paths named `ignore` out of scope unless explicitly authorized.
4. Use repository-wide searches and static-analysis results as evidence, not as proof by themselves. Preserve existing changes and distinguish this request's edits from unrelated work.

## Remove agent-added comments

Remove only comments that are clearly agent-added narration of the code or low-information justifications of an implementation decision. A comment's appearance in a new diff is not by itself evidence that it is agent-added or disposable.

Keep `// TODO` and other TODO comments, distinguishable human-written comments, comments of uncertain origin, license notices, tool/compiler/linter directives, and meaningful invariants or non-obvious rationale. Do not rewrite code or remove a comment when doing so would obscure a behavior constraint. Report uncertain cases rather than guessing.

## Remove redundant tests

Identify in-scope new or changed tests and the behavior each protects. Remove a test only when it is demonstrably redundant or protects behavior that is confirmed obsolete. For every deletion, state the specific surviving test that provides equivalent protection, or explain why the behavior is obsolete.

Preserve unique coverage of transformations, state transitions, filtering, boundaries, errors, integration, interactions, accessibility, and other behavior not protected elsewhere. A component test may uniquely protect user-visible behavior; never delete it merely because it tests a component, is inconvenient, or its value is uncertain. Tests outside the requested scope remain untouched unless they exist solely for production code confirmed dead in this cleanup. Test pruning by itself is test-only: do not make production changes during that phase.

## Remove confirmed dead code

Inventory candidate symbols and trace their actual production reachability before deletion. Search the repository for aliases, renamed imports, re-exports and barrels, namespace/default imports, wrappers, JSX, property and string references, dynamic lookup/imports, registries, dependency injection, routes, configuration, and framework conventions. Follow a reference through its callers to a real production entry point; an import or export alone does not prove liveness, and references among an unreachable group do not make that group live.

Separate production runtime and live type-only consumers from tests, helpers, mocks, stories, test-mode imports, and other development-only uses. A symbol used only by tests or test helpers is not production-live. Conversely, retain plausible public/external APIs, initialization side effects, dynamically selected code, live type-only dependencies, and framework-invoked code unless the relevant package/build/framework conventions establish they are unused. Treat static-analysis findings as leads and verify false positives and false negatives against source and entry points.

Remove only symbols, branches, or modules whose production deadness is confirmed. A confirmed dead-code change may edit production code and directly obsolete tests; keep meaningful tests for live behavior. Preserve uncertain candidates and document exactly what evidence or convention remains unresolved. Do not broaden into live-behavior changes, speculative simplification, or unrelated refactoring.

## Verify and report

Run relevant repository checks using the project's documented tooling. Compare baseline and final results for affected tests, lint, type checking, and build/compilation as applicable. Do not weaken tests, skip assertions, add suppressions, or claim that passing a reduced suite alone proves regression protection. Report pre-existing failures, unavailable checks, and unresolved uncertainty accurately; do not repair unrelated failures without authorization.

Use the caller-declared task/artifact output when supplied. Otherwise return concise findings without inventing a tracker or workflow artifact. The report should identify:

- repository, requested actions, scope/base, and relevant baseline/final checks;
- comment removals and important comments retained or left uncertain;
- each removed test and its surviving protection or obsolete behavior rationale;
- confirmed dead-code evidence, including production entry-point/reachability analysis and test-only consumers, plus uncertain candidates and missing evidence;
- files changed, exact commands and results, unavailable checks, and unresolved blockers.

When operating as a task worker, do not mutate workflow metadata or select/dispatch other work. Do not commit or push unless independently authorized.
