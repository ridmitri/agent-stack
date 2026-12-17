# How to process the product input

Treat this file as a sorting model, not a rigid procedure. Follow the structure defined in [framework.md](./framework.md).

## 1. Identify levels of abstraction

- Durable specifications (optional):
  - Product features that address user needs.
  - System design, technical stack.
- Delivery drivers:
  - Plan items in the consuming project’s `docs/plan.md`.
  - Optional backlog items in `docs/backlog.md`.
  - Product-item specifications at `docs/<item-id>/spec.md`.
  - Informal drafts and supporting notes in that item folder.

`docs/<item-id>/spec.md` is the product-item entry point. Product delivery files live under `docs/`.

## 2. Align the file structure

Output must transform the input materials into the structured documentation.

High-level durable documents must be short and clear. Features (`Fn`) and system-design units (`Sn`) are optional notes that help sort mixed materials into plan items. They are not `docs/plan.md` or `docs/backlog.md` item IDs. If they persist as files, store them in the folder of the latest open item that needs them, with links from earlier items.

Delivery drivers must produce one ordered list in `docs/plan.md` plus a folder `docs/<item-id>/` per item. Mixed inputs that are subject to automation still sort into `docs/plan.md` plus `docs/<item-id>/`. Mixed inputs that are not subject to automation sort into `docs/backlog.md` plus `docs/<item-id>/`, or into an existing folder-bearing backlog item’s spec. Do not invent a classifier beyond “not subject to automation.” Do not send backlog items through plan next-item selection. Apply the plan protocol to the backlog as [backlog.md](./backlog.md). Each plan item uses three kebab-case words, never reused, and is one workable, user-visible capability with verifiable acceptance. If the inputs contain specifications or implementation notes, place them as informal files in that item’s folder. Discoveries during plan-item execution still sort into `docs/plan.md` plus `docs/<item-id>/`, or into an existing folder-bearing item’s spec; they are not informal-only notes that never reach the list. Specify that follow-up using [plan.md](./plan.md). Do not route that follow-up onto the backlog.

Example:

```text
docs/plan.md
- open-user-dashboard
  - docs/open-user-dashboard/spec.md
    - title: Users can open dashboard
  - draft.md
    - Some technical implementation details
- invite-workspace-member

docs/backlog.md
- export-workspace-report
  - docs/export-workspace-report/spec.md
```

## 3. Gaps and Conflicts

List of conflicts: contradicting product requirements,  references to non existent files.

Format:
 - **Gap**: Title
	**Description**:
	**Recommended resolution**:

Unresolved gaps, including those found while executing a plan item, become blocked plan items or labeled questions in the item spec. Unresolved gaps on a backlog item become blocked backlog items or labeled questions in that item’s spec. Do not invent unsupported product decisions to fill them.
