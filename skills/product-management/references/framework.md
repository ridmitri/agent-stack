# Product delivery framework

This document describes the workflow for agentic product management.

It goes one step beyond the established "spec - plan - implement" framework. It introduces Roadmap, Features, and Design.

Features and Design are durable documents that guide task planning and execution.

## Identifiers and abbreviations

Use only the prefixes in this table. Do not invent other letter codes (for example P, T, E, UN, or PR/TR).

| Prefix | Name | Meaning | Allowed ID form | Example |
| --- | --- | --- | --- | --- |
| **F** | Feature | Durable user-facing capability in the product definition. Features address user needs and remain stable across milestones. | `Fn` | F1 |
| **S** | System design | Durable technical contract, invariant, component, or design unit in the system design. | `Sn` | S1 |
| **M** | Milestone | Capability-oriented delivery goal on the roadmap. A milestone is a user-visible capability, not a workstream or a system state. | `Mnn` | M01 |
| **R** | Requirement | Workable product or technical requirement nested under one milestone. Each requirement maps to one implementation task. Qualify the type in prose; do not change the prefix. | `Mnn-Rnn` | M01-R01 |
| **B** | Blocker | External precondition that must be true before the milestone's requirements can be accepted. A blocker is not a requirement and does not map to an implementation task. | `Mnn-Bnn` | M01-B01 |
| **D** | Draft | Informal specification or implementation notes attached to a requirement. Drafts are not durable; they are absorbed into the task spec or plan. | `Dn` | D1 |

**Numbering**

- Features and design units use sequential integers starting at 1: `F1`, `S1`.
- Roadmap identifiers use two-digit zero padding: `M01`, `M01-R01`, `M01-B01`.
- Requirement and blocker numbers restart at `01` for each milestone.
- Inside a named milestone heading, short forms `R1` and `B1` are allowed in examples. In the roadmap body and in every cross-reference, use the compound form `M01-R01` or `M01-B01`.
- List blockers above requirements in the same milestone, with the same checkbox formatting.

**Terms that are not ID prefixes**

- **DAG** — directed acyclic graph of milestone (and, when needed, requirement) dependencies. Write `depends_on: [M01]`, not a D-prefixed ID.
- **Spec / Plan / Implementation / Verification** — stages of the task that executes one requirement. Do not abbreviate them as S, P, I, or V identifiers.

## Project structure

```text
Product
├── Features — F1, F2, F3
├── System Design — S1, S2, S3
└── Roadmap
    ├── Milestone M01
    │   ├── B01 Blocker
    │   ├── R01 Product Requirement
    │   │   └── D1 Draft
    │   ├── R02 Product Requirement
    │   ├── R03 Technical Requirement
    │   └── R04 Product Requirement
    └── Milestone M02
        └── R01 Product Requirement
```

## Execution happens at the requirement level

```text
Requirement Mnn-Rnn
↓
Task
├── Spec
├── Plan
├── Implementation
└── Verification
```

## Roadmap operations

The roadmap consists of milestones. Each milestone includes requirements.

Milestones must be expressed as capabilities, not as states.

- **Good:** User can access the dashboard.
- **Bad:** Dashboard UI and API.

Requirements map to tasks and serve as spec inputs.

This is the **hardest part** because it requires adjusting the scope of each requirement so that it is workable in a single task. Conversely, task scope can inflate to address the requirement fully.

In case of a scope mismatch between tasks and requirements, the escape hatch is to be defined empirically after multiple iterations following this framework.

## Milestones

Example:

### M03 — Team Workspaces

- [ ] **M03-R01** — A user can create a workspace.
- [ ] **M03-R02** — A workspace owner can invite another user.
- [ ] **M03-R03** — An invited user can join the workspace.
- [ ] **M03-R04** — Members can access only data belonging to their workspace.
- [ ] **M03-R05** — Users belonging to multiple workspaces can switch between them.

## Use DAGs for milestones and requirements

Example:

```yaml
M01:
  goal: Authentication
  depends_on: []

M02:
  goal: Workspace membership
  depends_on: [M01]

M03:
  goal: Invitations
  depends_on: [M01]

M04:
  goal: Billing
  depends_on: [M02]
```
