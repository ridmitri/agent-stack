# Generate sprint YAML from a roadmap

Emit one sprint orchestrator file from a prepared roadmap. Do not execute tasks. Do not research, implement, or expand requirements into spec/plan/implement steps.

Canonical record shape: [sprint.yml](sprint.yml). Identifiers: [framework.md](framework.md). Task workspace creation: Skill `task-manager/references/new.md`.

## Required inputs

Extract from the user request. Stop if any are missing. Name the missing input. Write nothing.

| Input | Meaning |
| --- | --- |
| `ROADMAP` | Absolute path to `docs/roadmap.md` |
| `MILESTONE` | Milestone to encode, e.g. `M01`. Default: first milestone whose requirements are unchecked |

## Scope

One sprint file encodes exactly one milestone.

- Work items: every `Mnn-Rnn` in that milestone. One workflow record per requirement.
- Verification checks: every `Mnn-Bnn` in that milestone. One workflow record per blocker.
- Omit other milestones. Omit features (`F`), design units (`S`), drafts (`D`), and user-need traceability notes.
- Do not invent requirements or blockers. Do not split or merge roadmap entries.

## File to write

`<PROJECT_PATH>/docs/sprint_<n>.yml`

`n` is the milestone number without padding: `M01` → `sprint_1.yml`. Overwrite that path only.

## YAML schema

```yaml
task:
  skill: 'task-manager'
  role: 'orchestrator'
  projectPath: <relative to WORKSPACE_PATH>
  taskName: sprint_<n>
  branchName: sprint_<n>
  currentStep: <first Mnn-Rnn in this sprint>
```

`workflow` is one flat list. Record order:

1. All requirements, roadmap order.
2. All blockers, roadmap order.

`currentStep` is the first requirement id, even when the roadmap lists blockers above requirements. Blockers are `manual`; putting them first would halt the orchestrator before any work item runs.

### Requirement record (`R`)

```yaml
- id: Mnn-Rnn
  agent: worker
  inputs:
    - skill task-manager/references/new.md
    - <absolute ROADMAP>
    - |
      Follow new.md. Do not execute spec, research, plan, or implement.
      PROJECT_PATH=<absolute PROJECT_PATH>
      TASK_NAME=<T-rr_slug>
      Fully copy Mnn-Rnn from docs/roadmap.md into spec.md.
      Later phases belong in .meta.<T-rr_slug>.yml.
  status: todo
```

`id` equals the roadmap requirement id. No `outputs` key. Artifacts are defined by `new.md`.

`TASK_NAME`: `T-<rr>_<slug>`

- `rr` is the two-digit requirement index from `Rnn`: `M01-R01` → `T-01_...`; `M03-R01` → `T-01_...`.
- `slug`: snake_case from the capability title after dropping a leading `User can` / `Team can` / `Operators can` / `Product owners can`. Keep the first three distinctive words. Strip articles. Example: `User can invoke a safety-bounded command` → `safety_bounded_command`.

### Blocker record (`B`)

```yaml
- id: Mnn-Bnn
  agent: null
  inputs:
    - |
      Confirm Mnn-Bnn: <verbatim blocker sentence from the roadmap>.
      This is a verification check, not a work item. Do not create a task folder.
  status: manual
```

`id` equals the roadmap blocker id. No `new.md`. No task folder. No `outputs` key.

## Hard constraints

- Do not emit spec, research, plan, implement, verify, testing, quality, or review records.
- Do not attach `docs/product.md` or `docs/design.md` as inputs. Research inside each created task reads those via the project `AGENTS.md`.
- Do not paraphrase a requirement into the inline prompt. The inline prompt names the id and orders a full copy into `spec.md`.
- Do not add keys beyond `task` and `workflow` except a short YAML comment that the sprint delivers `Mnn`, that records are milestone tasks not inner task steps, and that blockers are verification checks.
- Absolute paths only for file inputs.
- Unique ids. Valid YAML.

## Chat output

Absolute path of the written file. No sprint YAML in chat. No summary.
