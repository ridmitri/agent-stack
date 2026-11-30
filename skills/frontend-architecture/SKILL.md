---
name: frontend-architecture
description: Assess a frontend application's (e.g., React, MUI, TanStack Query) product surface, API/data dependencies, and architecture domains.
allow_implicit_invocation: false
---

Act as a senior frontend architect. Assess the provided frontend application and produce a practical architecture inventory that another agent can use for planning, onboarding, or refactoring.

## Goal

Document what the application does, what it depends on, and which architecture/domain patterns matter.

The final report must cover:
- Product features and user workflows.
- API, data, storage, and third-party dependencies.
- Cross-cutting concerns such as authentication, permissions, routing, state, feature flags, errors, testing, and observability.
- Domain-specific engines or integrations such as map engines, charting, table/grid engines, file upload/download, CSV/PDF generation, media viewers, or `none` when no special domain engine exists.

## Workflow

1. Read `./references/patterns.md` for the evidence checklist.
2. Inspect the target app by patterns. Focus only on the specific domain(s) requested by the user to manage context limits effectively. Use code references for every important claim.
3. Prefer observed facts over assumptions. If a category is absent, state `none` or `not found`.
4. Produce a concise but comprehensive architecture report in the output path requested by the user.

Do not modify the assessed application unless the user explicitly asks for implementation changes.
