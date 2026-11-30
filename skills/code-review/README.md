# code-review skill

Frontend code review for React + TypeScript. Produces an actionable findings file under `.agents/artifacts/`.

## Apply the skill

```
/code-review
```

Optionally pass a diff, file list, or suffix:

```
/code-review src/components/Foo.tsx
/code-review my_feature          # uses my_feature as artifact suffix
```

Without arguments the skill checks git status, finds changed files, and reviews them.

Output is written to `.agents/artifacts/code_review_<suffix>.md` — not to chat.

## Add new rules

1. Add or edit a file in `references/`. Follow the format in any existing file: one rule per section, one ❌/✅ pair, no "Why" sections.
2. If the rule applies conditionally, add an `alwaysApply: false` frontmatter and register the load condition in `SKILL.md` under **Rules**.
3. Run the update prompt to verify quality:

```
read references/update-prompt.md and apply it to the references/ directory
```

The update prompt checks for duplication across files, verbose explanations, and bloated examples, then rewrites any file that needs it.
