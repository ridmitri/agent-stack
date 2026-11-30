---
description: General frontend rules
globs:
  - "**/*.{ts,tsx}"
alwaysApply: false
---

# General Frontend Rules

## Priorities (in order)
1. Correctness and regressions
2. Readability
3. Style consistency
4. Accessibility and UX behavior
5. Performance

Ignore `package-lock.json` unless the file is broken (for example, merge artifacts or invalid JSON).

## Required Checks
- Redundant or dead code
- Duplicated logic and copy/paste blocks
- React best practices (hook rules, effect dependencies, list keys, state ownership)
- Correct use of third-party APIs (UI libraries, routing, data fetching, forms)
- Readable and concise structure
- Large nested components/functions that should be split into helpers or child components

## Code Design
In this prompt, "unit" means function, component, or hook.
Apply hook-specific rules separately (for example, never call hooks conditionally).

### Must Fix
- **Exact duplicate code blocks** (3+ lines) -> Extract to a shared helper or component.
- **Duplicate state update logic** for the same state -> Extract to a single updater/helper.
- **Repeated magic values/arrays** used 2+ times -> Extract to named constants.
- **Mixed concerns in one unit** (for example, heavy UI rendering + data transformation + side effects) -> Split by concern.

### Allow
- **One-line duplication** when extraction hurts clarity.
- **Similar error handling** when contexts differ.
- **Small one-off local helpers** when extraction adds indirection.

### Avoid Over-Abstraction
- Do not introduce generic helpers for a single call site.
- Keep domain-specific names; avoid vague `utils` that hide intent.

### Naming
- Use consistent naming for operations on the same state.
- Prefer `verb + domain object` (for example, `updateFilters`, `removePhoto`).
- Keep identifiers short and clear; avoid non-standard abbreviations.

### Data Flow and Coupling
- Always pass the minimum required payload to a unit.
- Prefer up to 5 parameters; if more are needed, use a typed object parameter.
- Perform data shaping close to usage unless the transformation is shared.
- Avoid deep prop drilling; prefer composition, local context, or dedicated hooks when justified.
- Prefer pure functions for data transformations.

### Memoization Policy (Mandatory)
- Minimize `useMemo` and `useCallback`; do not use them for speculative performance optimization.
- Allowed uses:
  - Avoid dependency-driven infinite loops (for example, stable object/array/function references used in effect/query dependencies).
  - Preserve idempotent data transformations inside hooks when unstable references would break deterministic hook behavior.
- In React components, treat `useMemo`/`useCallback` as an exception, not default style.
- Flag unnecessary memoization in components as an issue and suggest plain values/functions unless one of the allowed uses applies.

### Data Ownership and Locality (Mandatory)
- For every changed React component, inspect each fetched or shaped value from `useQuery`/`useInfiniteQuery` and from local transformations (`useMemo`, `map`, `filter`, `reduce`, indexing).
- For each value, compute:
  - `Local Uses`: number of reads in the same component (including JSX usage).
  - `Child Consumers`: number of child props that receive this value.
- Must-fix condition:
  - `Local Uses = 0` and `Child Consumers = 1` -> move fetch/shaping to the consuming child component.
- Allowed exceptions (must be explicitly written in review output):
  - Value is consumed by 2+ children.
  - Value is required for parent-level routing, gating, layout, or permissions.
  - Parent intentionally prefetches shared data for UX and the reason is stated.
- Also flag pure pass-through smell:
  - Parent computes data (especially via `useMemo`) and only forwards it to child props.
