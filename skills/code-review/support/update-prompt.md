---
description: Meta-prompt for optimizing skill reference files for LLM agents
alwaysApply: false
---
# Optimize Skill Reference Prompts

Target audience: LLM coding agents, not humans.

## Input

A directory of `.md` reference files used as context for an LLM agent skill.

## Task

Review all files in the directory and rewrite them as concise, actionable, DRY specs.

## What to cut

1. **"Why" / "Benefits" / "Rationale" sections** — agents need the rule and the pattern, not persuasion.
2. **"Exception: there are NO exceptions"** — if the rule says "never", don't restate it.
3. **Teaching basics** — don't explain language features the agent already knows (e.g. TS union types, generics).
4. **Redundant examples** — one ❌/✅ pair per rule. Remove second/third variations showing the same point.
5. **Per-category example bloat** — if a rule applies to variables, functions, types, and constants, show one combined ❌/✅ block, not four separate ones.
6. **Decision trees and weighting systems** — compress to a short priority list or single sentence.
7. **Marketing lists** (e.g. "Semantic clarity, Better props, Consistent spacing, Less verbose, Better accessibility") — delete entirely.

## What to fix

1. **Cross-file duplication** — each rule lives in exactly one file. If the same rule appears in two files, keep it in the most specific one and remove the other.
2. **Overlapping sections within a file** — merge "Forbidden patterns" with "Required style" when they restate each other.
3. **Confusing examples** — if ❌ and ✅ show identical code, add inline context or drop one.

## What to keep

1. The rule statement itself — one sentence.
2. One ❌/✅ code pair per rule.
3. Edge cases or exceptions that prevent misapplication — as a single inline sentence after the rule, not a subsection.
4. Concrete values: file paths, config keys, import paths, utility names.

## Target format per rule

```
## Rule Name

[One-sentence rule.]

\```lang
// ❌
bad

// ✅
good
\```

[Optional: one-sentence edge case.]
```

## Process

1. Read all files in the directory.
2. Identify cross-file duplicates and pick one canonical location for each.
3. Rewrite each file following the cuts and format above.
4. Report before/after line counts per file.
