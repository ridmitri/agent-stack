# agent-stack

A set of prompts and skills for AI-assisted development.

## Cloud skill setup

Run the setup script on Unix after checking out agent-stack, before starting the agent.

```sh
./scripts/setup-skills.sh
```

This installs every bundle from `skills/` into `.agents/skills/` in the agent-stack checkout. To install into another existing project, pass its root directory.

```sh
./scripts/setup-skills.sh /path/to/project
```

The script uses the bundles from this checkout, including `task-manager`. It preserves bundled references and helper scripts. Reruns skip matching bundles and report conflicts with existing project-local bundles.

## Task Manager

The Task Manager skill implements an orchestrator pattern. Its core idea is to use CI pipeline design for a multi-step task workflow.

The key artifact is a task metadata file called `.meta.<taskName>.yml`.

The default workflow assigns specification work to an engineer, verifies the plan
with a bounded `kind: checks` record, implements checklist items, then runs
`build_verification`. The orchestrator accepts clear requests to run a named
record and carries recoverable failures into another attempt. Existing interview
records remain supported.

The developer experience is designed around a single chat with an orchestrator agent that loads the metadata file and executes steps according to the protocol in the `orchestrator.md` reference.

In practice, that means:

1. Open a chat window
2. Drag and drop the metadata file
3. Type `run full flow`
4. The orchestrator runs all tasks defined in the default template `.meta.template.yml`

### Key features

1. Agent-agnostic durable session

Task metadata is just a file, which makes it easy to interrupt a session and switch between agents. Just open a new chat, drag and drop the file, and type `what next`.

2. Token efficiency

The workflow consists of standard spec-driven development steps. A step can produce an output file that is later fed to the next step. Similar to CI pipelines, steps can run in parallel.

Depending on the complexity of the step, the `agent` field can specify a subagent with a specific model. Steps represent scoped and well-defined tasks. They do not require frontier models and rarely exceed the 100K-token smart zone. As a result, the workflow consists of predefined calls to subagents with specific models.

3. Automatic progress tracking

Task metadata represents a dense log of all executed steps and their statuses. It is trivial to assess task progress by asking the orchestrator `what is left`. There is no need to assess the plan against the code diff.

### Agents

The `agents` directory contains subagent configs for task-manager roles: engineer, worker, designer and others. They define the agent’s model, effort where supported, and general working instructions. The orchestrator supplies the instructions for each specific task.

This keeps subagents generic while allowing them to load the skills relevant to the supplied prompt.

## Skills discovery principles

**Avoid dependencies across skills**

Although direct dependencies can work well, they can be hard to maintain. Prefer skills that can be used independently. An exception is when an orchestrator sends a subagent a specific skill reference needed for its task.

**Design skills for discovery**

Write clear skill descriptions so an agent can discover a relevant skill from the user’s intent. For example, `research dependencies of X` may trigger a `code-research` skill without a slash command or an explicit instruction to load it.

This provides more predictable outcomes and better steering of subagents.

