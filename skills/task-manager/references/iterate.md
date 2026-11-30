# Create an iteration artifacts

Create artifacts for a requested iteration.

## Required inputs

- A user prompt or a file describing the requested iteration.

If the user did not provide an iteration prompt, stop and ask for it. Do not create an iteration file.

## Scoped investigation

1. Read the user prompt and identify the iteration's exact behavior, boundaries, and acceptance needs.
2. If images are provided, dump all user instructions placed of these images to the iteration spec file and keep the reference to each image.
3. Read all linked research artifacts and select only the file references, patterns, components, APIs, and modules relevant to the scope.
4. Ignore research sections and code paths unrelated to the requested iteration. Do not expand the iteration to cover adjacent issues.

## Output

Create `<project-root>/.work/<task-name>/iteration_N_spec.md`, where `N` is one
greater than the highest numeric `iteration_N_spec.md` suffix. Start with
`iteration_1_spec.md` when none exists.

Do not create, edit, or update any other artifact in the task folder. Do not modify source code, tests, configuration, documentation, generated files, or version-control state.

Use this structure:

```markdown
# Iteration N - <short title>

## Scope

<Concise description derived from the user prompt, all instructions from provided screenshots.>
