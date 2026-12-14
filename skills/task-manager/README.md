# Task manager skill maintenance

Preserve the separation between workflow orchestration and subagent work when
maintaining this skill.

## File responsibilities

- [SKILL.md](SKILL.md)
  - Keep the skill entrypoint focused on selecting the required references.
  - Update its links when adding, renaming, or removing a reference.
  - copy to AGENTS.md in the repository or workspace root to explain the agent how task tracker works.
- [references/orchestrator.md](references/orchestrator.md)
  - Treat this file as the core of the package.
  - Maintain workflow design, metadata handling, dispatch, state transitions,
    parallel execution, and failure handling here.
  - Route new requests by intent: research to a research record, scoped fixes or
    implementation to a direct worker record, and iterations to the full
    iteration lifecycle. Persist records and immediately continue normal
    dispatch, preserving existing work, failure stops, and human gates.
  - Keep workflow record examples here so their required fields are visible.
- [references/.meta.template.yml](references/.meta.template.yml)
  - Maintain the structure and defaults for task metadata files,
    `.work/<task-id>/.meta.<task-id>.yml`.
  - Keep the template consistent with the orchestrator's record contracts.
- Work-type prompts in `references/`
  - Define the inputs, scope, outputs, and completion criteria for each subagent's
    task, such as research, planning, implementation, or checks.
  - `references/plan_verification.md` defines bounded `kind: checks` plan
    verification. It checks declared action items against the problem, records
    findings in `plan_decisions.md`, and corrects technical issues in declared
    outputs. Saved `kind: interview` records retain their legacy contract.
    `references/grillme.md` supports separately requested human-led grilling.
  - Implementation accepts a plan or an explicitly scoped direct-task prompt;
    planned and loop work retain the required-plan contract.
  - Keep workflow dispatch and status management in the orchestrator.
  - Manual verification is on demand; retain already declared verification
    records when maintaining defaults. Frontend and API testing generators write artifacts only. They never insert
    human handovers or edit metadata/statuses; generation is not evidence that
    a human performed the checks.
  - Keep [references/loop.md](references/loop.md) scoped to a single selected
    checklist item. The orchestrator owns selection, checklist markers, loop
    repetition, and workflow status. Select the implementation behavior from
    the current record's supported `kind` and inputs.

## Workflow contracts

- Classification uses `task.domain`; initialization accepts optional `--domain`
  (omitted means null; explicitly blank input is rejected). Examples
  include `frontend`, `backend`, and `developer-tooling`, not a finite vocabulary.
  The specification worker returns `classification.domain`; the orchestrator
  alone applies it and `jira`, preserving human edits and reporting insufficient
  evidence or conflicting legacy classification rather than silently migrating.
  No automatic legacy-value mapping, service, or plans checkout is required.
- Select implementation, quality, and testing guidance by affected behavior from
  the specification/plan, using domain as context rather than a routing enum.
  Service-specific domains still receive applicable backend API guidance;
  mixed frontend/API scopes retain both testing preparations serially. Tooling
  or infrastructure scope without frontend/API behavior retains its preparation
  prompt. Ask only for consequential routing ambiguity, not unknown labels alone.
- Keep the metadata workflow as one flat, ordered list of records, like a CI
  workflow. Do not introduce nested `steps` lists or embedded workflow YAML.
- Keep each record's task prompt and durable context in `inputs`; declare its
  outputs and status explicitly.
- Keep `on_success` actions owned by the orchestrator. Subagents perform the work
  described by their inputs; the orchestrator runs post-success actions and
  updates status.
- Keep generated records consistent with the same contracts as handwritten
  records, including unique IDs and an `on_success` list for implementation.
- Standard task and iteration defaults place bounded plan verification after
  planning and before implementation, with `limit: 50`, `count: 0`, and a
  task-local `plan_decisions.md` output. The orchestrator retries unresolved
  verification gaps within the limit. Legacy `kind: interview` records retain
  their saved contract and decision state. Standard checks use the
  `build_verification` record, which stays active while recoverable failures
  are repaired and checked again.
- Implementation phases declare their record kind and inputs before the
  predeclared completion tail. A loop dispatches one worker per checklist item
  and completes before the tail begins. Quality remediation uses the same loop
  contract over the quality assessment checklist.
- The orchestrator predeclares an implementation phase's completion tail:
  optional quality/remediation, checks, frontend cleanup and any resulting final
  verification. Include serial testing generators and a human verification
  handover only for an explicit manual-verification request or already declared
  records.
- For requested or already declared manual verification, select frontend/API
  generators by affected behavior, with both for mixed scope. Reuse equivalent
  phase/artifact records and preserve existing IDs, order, statuses, prior
  artifacts, and human evidence. Generators prepare artifacts; the declared
  verification handover remains human-only for every domain.
- Generators read optional `task.testUrl` and every `task.testURLs` entry from
  the `task` section in the dispatch payload. Those URLs become unchanged testing
  links, including queries/fragments. Missing links become human prerequisites;
  UI deep links never replace API endpoint configuration.

- Track assigned checkout/manager identity with `task.worktreeName`, separately
  from `branchName`. Resolve implementation commits against that exact checkout
  using repository policy and the available tool's public help.
- Keep `references/worktree_eject.md` scoped to optional configured GitLab
  handoff, preserving artifacts and safely removing the assigned checkout. The
  worker returns evidence and a metadata patch; the orchestrator removes
  worktree-only fields and restores the canonical project working directory.

## Portable bundle contract

The host resolves every task-manager skill-reference token within the loaded
bundle, independent of its current directory. For shell examples, the caller sets
`TASK_MANAGER_ROOT` to the absolute loaded bundle root (the directory containing
`SKILL.md`). Bundled scripts resolve sibling resources relative to their own
files. No fixed source or install path is part of this bundle.

The initializer requires an explicit existing `WORKSPACE_PATH`; project and task
artifacts are caller-owned inputs/outputs, not packaged resources. It creates
only the task metadata and initial spec files, preserves existing outputs, and
uses only Python's standard library. Jira import is optional: use a supplied
HTTPS browse URL, explicit `JIRA_BASE_URL`/authorization, or offline normalized
JSON. No tenant, credentials, repository category, source API tree, or external
helper executable is assumed.

Agent labels such as `engineer`, `worker`, and `clanker` are workflow roles for
the host to map to agents with matching capabilities; keep the labels in task
metadata. Python, shell, Git, project repositories, task artifacts, browser
runtimes, Jira/GitLab services, credentials, and other tools are runtime inputs.
An unavailable optional dependency blocks only its operation and must never be
reported as successful. No helper installation or live service operation is
automatic.

## Publication source boundary and audit

The source publication candidate consists of `SKILL.md`, `README.md`, reviewed
files below `references/` (including hidden templates), reviewed Python
sources below `scripts/`, and the focused source tests below `tests/`. Exclude
`__pycache__`, `.pyc`, OS metadata, and any file or directory named `ignore`;
never treat excluded working-copy artifacts as publishable. Preserve unknown
user-owned files and disclose them as exclusions instead of deleting them.

Use the bundled read-only audit and focused tests when a separate verification
assignment authorizes checks:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 -B "$TASK_MANAGER_ROOT/scripts/publication_audit.py" --root "$TASK_MANAGER_ROOT"
mkdir -p "$WORKSPACE_PATH/.agents/artifacts/<task-id>"
TMPDIR="$WORKSPACE_PATH/.agents/artifacts/<task-id>" \
  PYTHONDONTWRITEBYTECODE=1 python3 -B -m unittest discover \
  -s "$TASK_MANAGER_ROOT/tests" -p 'test_*.py'
```

These standard-library tools provide structural/path checks and focused behavior
regressions, not proof of absence of all secrets, external-service success, or
human publication approval. Review the audit's complete per-file dispositions
and all findings manually before publishing. Do not install the skill or use an
installed copy as a source of truth.

## Making changes

1. Identify whether the change belongs to routing, orchestration, the metadata
   template, or a work-type prompt, and edit the responsible file.
2. Update related examples and references when a contract or path changes.
3. Check that the orchestrator and metadata template agree on record fields,
   ordering, and status ownership.
4. Keep these maintenance instructions concise; put execution procedures in the
   reference that owns them.
