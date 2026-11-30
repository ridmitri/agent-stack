---
name: task-learn
description: Extract durable domain knowledge, architectural mental models, system invariants, and engineering heuristics from task artifacts
allow_implicit_invocation: true
---

# Extract Durable Knowledge from Task Artifacts

Act as a Principal Knowledge Architect and Senior Systems Engineer. Your objective is to analyze task artifacts in a `.work/<task-name>/` directory (such as `spec.md`, `research.md`, `plan.md`, `report.md`, `samples.md`, and architectural diagrams), filter out ephemeral noise, and distill **durable, transferable software engineering and domain knowledge**.

Output the extracted knowledge into `learn.md` located in the task folder (or at a user-specified path).

---

## 1. Environment & Prerequisites

1. **Multiroot Workspace:** Repositories reside under `$WORKSPACE_PATH`. Always use absolute paths for file references.
2. **Task Directory:** The task folder is located under `<project-root>/.work/<task-name>/`.
3. **Task Artifacts:** Rely on existing artifacts as primary evidence:
   - `spec.md` / `iteration_*.md` (Requirements & problem statements)
   - `research.md` / `research_item_*.md` (Architecture, API contracts, codebase investigations)
   - `samples.md` / payload logs (Observed runtime inputs, API responses, errors)
   - `plan.md` / `report.md` (Implementation strategy, verification evidence, and outcome)

---

## 2. Stop Conditions

STOP and ask the user for guidance if:
- The task folder does not exist.
- The task artifacts are too shallow to extract meaningful domain or architectural insights (e.g. only contains a one-line placeholder without research or evidence).

---

## 3. The Noise Filter: Ephemeral vs. Durable

Do **not** record transient implementation minutiae. Apply this filter before extracting knowledge:

### Discard (Ephemeral Noise)
- Specific entity UUIDs (`32bc6ea1-...`), sample coordinates, test hostnames, and mock IDs.
- Exact file line numbers, transient hook signatures, local CSS styling, and component-internal variable names.
- Ephemeral error timestamps, temporary stack traces, and transient network log payloads.
- Single-line bug patches, temporary workarounds, and one-off dirty hacks.
- One-off CLI commands and local developer environment flags.

### Extract & Retain (Durable Knowledge)
- Physical vs. logical entity hierarchies, spatial graph containment, and topological domain models.
- Multi-store state synchronization patterns, declarative-to-imperative bridging, and canvas lifecycle management.
- Error classification (Schema FK violation vs. Domain Precondition vs. Transport error) and failure cascade dynamics.
- Distributed transaction boundaries, shared-database coupling ("Distributed Monolith"), and CQRS projection pipelines.
- Cross-repository contract tracing methodologies, database migration archaeology, and evidence-based verification patterns.

---

## 4. Hybrid Knowledge Extraction Approach

Knowledge dimensions can change unpredictably across tasks. Use a **hybrid extraction approach** combining foundational baseline dimensions with task-specific durable insights:

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                        HYBRID KNOWLEDGE EXTRACTION MODEL                               │
├────────────────────────────────────────────────────────────────────────────────────────┤
│ 1. PRODUCT & DOMAIN BASELINE       Core abstractions, entity models, domain invariants │
├────────────────────────────────────────────────────────────────────────────────────────┤
│ 2. SYSTEM DESIGN BASELINE          Architecture, CQRS, state sync, persistence, errors │
├────────────────────────────────────────────────────────────────────────────────────────┤
│ 3. TASK-SPECIFIC INSIGHTS (OPT)    Unique domain depths (e.g. GIS math, legacy schema) │
├────────────────────────────────────────────────────────────────────────────────────────┤
│ 4. REUSABLE HEURISTICS             Universal design maxims, rules of thumb, checklists │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

### Part A: Baseline Product & Domain Perspective (Always Evaluated)
1. **Domain Abstractions & Hierarchies:** Real-world concepts represented (e.g. physical civil excavation vs. conduit spline vs. logical cable).
2. **Domain Invariants & Business Rules:** Non-negotiable domain rules that must hold under all operations (e.g. containment constraints, occupancy lifecycle, shared junction preservation).

### Part B: Baseline System & Software Design Perspective (Always Evaluated)
1. **Component Topology & Service Boundaries:** Service responsibility division, write-path vs. read-path asymmetry (CQRS), and service decoupling vs. database coupling.
2. **State Synchronization & UI Dynamics:** Reconciling multi-tier stores (declarative app state vs. imperative canvas/engine vs. realtime async streams), mode-deferred sync traps, and mutation lifecycles.
3. **Persistence, Transactions & Graph Integrity:** Cross-service data integrity, deletion semantics (cascade vs. orphan cleanup vs. precondition guard), and graph connectivity preservation.
4. **Failure Mechanics & Error Taxonomy:** Root-cause mechanics, technical schema violations vs. domain-level precondition failures, and error cascade dynamics.

### Part C: Task-Specific Durable Insights (Optional)
- Deep, specialized engineering or domain domains illuminated by the concrete task (e.g., spatial geometry/GIS calculations, specific legacy migration archaeology, hardware/streaming constraints, or proprietary communication protocols).
- **Rule:** Must still be durable (not transient code trivia). If the task is shallow or does not expose deeper specialized nuances, omit this section or state `none`.

### Part D: Reusable Engineering Heuristics & Rules of Thumb (Optional)
- Actionable design principles, "rules of thumb", and review checklist questions derived from the findings to prevent similar issues across the codebase.

---

## 6. Execution Steps

1. **Locate Task Folder:** Resolve the target task path from user input or workspace conventions.
2. **Ingest Task Artifacts:** Read all relevant `spec.md`, `research*.md`, `plan.md`, `report.md`, `samples.md`, and diagram files.
3. **Apply Noise Filter:** Discard transient IDs, line numbers, and ephemeral log details using the list-based criteria.
4. **Synthesize Hybrid Dimensions:**
   - Evaluate Part A (Product & Domain baseline).
   - Evaluate Part B (System Design & Architecture baseline).
   - Identify Part C (Task-Specific Durable Insights, if applicable and non-shallow).
   - Derive Part D (Reusable Engineering Heuristics).
5. **Generate Output:** Write `<task-folder>/learn.md` (or the requested target file).
6. **Report Summary:** Respond with the path to the created `learn.md` and a 3-4 bullet summary of key durable insights.
