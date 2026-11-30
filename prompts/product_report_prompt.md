---
name: product-report
description: Analyze the current task workspace and produce a concise product-progress report
allow_implicit_invocation: true
---

# Product Progress Report

Analyze the current task workspace and produce a concise product-progress report for the migration represented by this workflow.

The report is intended for engineering/product management. Its purpose is to explain what the apparently high-level migration scope actually decomposes into, what has already been implemented, what remains, what the implementation depends on, and where decisions are still required.

This is **not** a code-quality report, activity log, or chronology of agent work.

## Core framing

Treat the original ticket/specification as high-level product scope that becomes more concrete as it is translated into the new architecture.

Do NOT frame later work as:

* "features we discovered"
* "things we did not know"
* "unexpected old functionality"
* "the engineer learned that..."
* "AI found..."

Instead use language such as:

* "the migration scope decomposes into..."
* "implementation of this capability requires..."
* "the implementation was subsequently elaborated to cover..."
* "the migration includes the following behavioral units..."
* "later iterations made the implementation requirements more explicit..."
* "the high-level capability maps to several implementation concerns..."

The report must describe the system and the migration scope, not anyone's prior knowledge or estimation ability.

## Source selection

Start from the workflow metadata file and use it as an index of relevant artifacts.

Focus on:

1. `spec.md`
2. `plan.md`
3. every `iteration_*.md` that exists, regardless of numbering gaps
4. implementation steps generated from the original plan
5. implementation steps generated from iterations
6. the current production source files touched by those implementation steps
7. narrowly relevant research artifacts when needed to establish a dependency, legacy-parity requirement, API/data contract, or reason for an iteration

Useful research may include files such as:

* `research_path_forward.md`
* `research_spline_labeling.md`
* `research_lacking_features.md`
* `research_network_nodes.md`
* `research_network_objects_persistence.md`

Use research as supporting context, not as evidence that product functionality was delivered.

## Explicitly exclude

Ignore these as intermediate engineering chores:

* cleanup steps and cleanup reports
* code-review steps and remediation tasks
* quality assessments and quality remediation
* formatting/lint/typecheck/check steps
* test-suite maintenance
* test refactoring
* review-comment remediation
* commits and pushes

Do not list them as accomplishments.

Do not count the number of files changed, tests added, commits made, agents run, or workflow steps completed as product progress.

Testing artifacts may be consulted only when they are necessary to understand a product behavior that subsequently became an iteration. Testing itself is not an implementation unit.

## Determine the final state

Do not assume that a workflow step marked `done` proves that a product capability is currently implemented.

Use this evidence hierarchy:

1. current production source code
2. latest relevant iteration
3. earlier iteration / plan
4. research/specification

Later iterations supersede earlier assumptions where they conflict.

Use implementation-task outputs to locate the relevant current source files and inspect them.

If the evidence is insufficient to say a capability exists in the current implementation, mark it as uncertain rather than completed.

## Reconstruct the implementation decomposition

Build a product-level decomposition of the migration.

An **implementation unit** should represent a meaningful product behavior or architectural capability, for example:

* selecting the spline kind
* filtering valid spline-element types
* loading the complete paginated type catalog
* editing Telekom-specific attributes
* assigning child elements / containment
* persisting containment
* selecting a parent network node
* persisting the parent-node relationship
* resolving the current project
* preventing cross-project editing
* distinguishing API backends
* editing network-node fields
* creating versus editing a network node
* preserving unsaved drawn geometry until Save

These are examples only. Derive the actual decomposition from the artifacts and source.

Do not create one row per React component, hook, file, workflow task, or iteration unless it genuinely corresponds to a distinct product behavior.

Merge related implementation tasks into one implementation unit where appropriate.

Conversely, split a large plan item when later iterations show that it actually consists of multiple independently meaningful behaviors.

## Track scope evolution

Use the original `plan.md` as the initial engineering decomposition.

Then process iterations in chronological order.

For each iteration, determine whether it:

* completes part of the original decomposition;
* makes an existing implementation unit more explicit;
* adds a missing part of an already-known high-level capability;
* corrects behavior required for that capability to actually work;
* introduces a new product-level implementation unit;
* introduces or exposes a dependency;
* leaves a requirement unresolved.

Do not present this as "scope discovery."

Present it as **progressive implementation decomposition / scope elaboration**.

For example:

> Parent-node support was part of the legacy labeling capability; later decomposition made the required selector, project-scoped data source, persistence and hydration lifecycle explicit.

rather than:

> We discovered that spline elements have parent nodes.

## Status model

Assign every product-level implementation unit exactly one status:

* **Completed** — present in the current implementation and supported by concrete evidence.
* **Partial** — meaningful parts exist, but some required behavior remains.
* **Remaining** — required by the migration decomposition but not currently implemented.
* **Decision required** — implementation cannot be unambiguously completed without a product, UX, architecture, or scope decision.
* **Unclear** — artifacts conflict or current implementation cannot establish the state.

Do not use percentage-complete estimates.

## Dependencies

For each implementation unit, identify important dependencies where applicable.

Focus on dependencies that explain engineering scope, such as:

* backend endpoints/services
* API contracts / protobuf fields
* persistence split across multiple APIs
* project identity
* material/type catalogs
* containment APIs
* legacy compatibility
* other migrated components
* shared editor infrastructure
* asynchronous data loading
* create/edit lifecycle
* Mapbox/drawing lifecycle

Do not list generic dependencies such as React, MUI, TypeScript, or unit testing unless they materially constrain the product implementation.

## Decisions

Create a decision item only when there is an actual unresolved choice.

Examples:

* which legacy behavior is intentionally retained
* whether a behavior belongs in the current migration scope
* UX behavior not established by requirements
* conflicting requirements between legacy behavior and current design
* backend contract needed but not defined
* whether compatibility behavior should remain

Do NOT turn ordinary engineering work into a "decision."

If source and requirements already establish the answer, report it as implementation work rather than asking management to decide it.

## Output

Write the report to `product_progress.md`.

Use this structure:

# <Task> — Product Progress

## Manager update — ready for JIRA or Slack

Write a standalone update of 80–150 words in plain language, ready to paste into a JIRA comment or Slack message. Use one short paragraph or up to five short bullets.

Cover:

* **Progress:** what product outcome is now implemented and how it moves the feature forward.
* **Current scope:** what the current delivery includes, expressed as user-facing capabilities.
* **Scope change:** how that scope differs from the original ticket/specification, if it does. Distinguish a clearer definition of the same scope from an actual addition, reduction, or split into separate deliveries.
* **Next step:** the next meaningful product outcome and any blocker or scope decision that management needs to resolve.

When the full feature is too large for one delivery, state the current delivery boundary and which capabilities are deferred or proposed for a later delivery. Clearly distinguish an agreed scope split from a recommendation or unresolved decision. Do not invent a scope reduction or imply that a proposed split has been approved. If no scope change is supported by the evidence, say the delivery scope remains unchanged.

Keep this update focused on forward progress and the actual scope of delivery. Omit technical details, source references, implementation-unit counts, internal workflow terminology, and engineering chores. Do not equate implementation with release or availability to users unless the evidence supports it. Do not invent delivery dates or commitments.

---

## Executive summary

Write 3–6 short paragraphs.

Explain:

* what high-level capability is being migrated;
* what it decomposes into at implementation level;
* the current overall state;
* the most important dependencies;
* the most significant remaining work or decisions.

Do not describe agent activity.

Do not defend or criticize estimates.

Do not say that functionality was "discovered."

---

## Implementation decomposition

Use a table:

| Implementation unit | Product behavior | Status | Dependencies | Evidence / current state |
| ------------------- | ---------------- | ------ | ------------ | ------------------------ |

Keep implementation units product-oriented.

`Evidence / current state` should briefly reference concrete source files, plan sections, or iterations that substantiate the status.

Group related units under meaningful product areas if the table becomes large.

---

## Completed implementation

Summarize completed product capabilities in coherent groups.

Explain what the user/operator can now do.

Prefer statements such as:

> Spline classification is implemented, including kind selection and project-supported type filtering.

over:

> Added SplineKindTabs.tsx and modified useApiNetworkGeojson.ts.

Mention implementation details only when they explain meaningful complexity or dependencies.

---

## Scope elaborated through iteration

Summarize how the high-level migration decomposed beyond the initial plan.

For each significant area use:

**<Capability>**

Initial representation: <how the original plan represented it>

Implementation decomposition: <what concrete behaviors are actually required>

Current state:
<completed / partial / remaining>

This section is especially important.

Its purpose is to show why one apparently simple migration capability corresponds to multiple engineering units without implying that those product capabilities were previously unknown.

---

## Dependencies and integration boundaries

Describe the important cross-system dependencies.

For each dependency explain:

* what capability depends on it;
* which system/API/component owns it;
* why it affects the migration;
* whether the dependency is satisfied or still blocking work.

Pay particular attention to cases where one visible UI behavior requires multiple persistence mechanisms or services.

---

## Remaining implementation

List only actual product implementation still required.

Use:

| Remaining unit | What is required | Dependency/blocker | Source |
| -------------- | ---------------- | ------------------ | ------ |

Do not include cleanup, refactoring, testing chores, review findings, formatting, or code-quality improvements.

If no remaining implementation is supported by the artifacts, explicitly say so.

---

## Decisions required

Use:

| Decision | Why a decision is needed | Available evidence | Consequence |
| -------- | ------------------------ | ------------------ | ----------- |

Only include genuinely unresolved product/scope/architecture decisions.

If there are none, say:

> No unresolved product or scope decisions were identified from the available artifacts.

---

## Progress snapshot

End with a compact snapshot:

**Completed implementation units:** N
**Partial implementation units:** N
**Remaining implementation units:** N
**Decision-required units:** N

Then give one short paragraph describing the state of the migration.

Do not calculate a percentage.

The denominator has changed as the high-level migration was decomposed, so a percentage would imply false precision.

## Writing style

Write for a team lead, product owner, or CTO who does not need code-level detail.

Be factual and concise.

Avoid personal framing.

Avoid statements about who should have known something.

Avoid blaming specifications, tickets, AI, product, or engineering.

Avoid phrases such as:

* "we discovered"
* "surprisingly"
* "unexpected complexity"
* "this was underestimated"
* "hidden feature"
* "unknown requirement"

Prefer:

* "the capability decomposes into"
* "implementation requires"
* "the migration includes"
* "later iteration elaborated"
* "the current implementation covers"
* "remaining implementation consists of"

The final report should make visible the amount of real product functionality represented by the migration without turning the report into a defense of the engineer doing the work.
