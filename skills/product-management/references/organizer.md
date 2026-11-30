# How to process the product input

## 1. Identify levels of abstraction

- Durable specifications:
  - Product features that address user needs.
  - System design, technical stack.
- Intermediate specifications that drive delivery:
  - Milestones.
  - Product requirements.
  - Task specifications.
  - Drafts of implementation details.

## 2. Align the file structure

Follow the structure defined in [framework.md](./framework.md).

Output must transform the input materials into the structured documentation.

High-level durable documents must be short and clear.

Delivery drivers must create a nested structure based on the roadmap, milestones, and requirements. If the inputs contain specifications or implementation notes, these files must be connected to their requirements.

Example:

```text
Milestone M1
- R1: Users can open dashboard
  - Draft D1:
    - spec.md
      - title: Users can open dashboard
    - draft.md
      - Some technical implementation details
- R2:
```

## 3. Gaps and Conflicts

List of conflicts: contradicting product requirements,  references to non existent files.

Format:
 - **Gap**: Title
	**Description**:
	**Recommended resolution**:
