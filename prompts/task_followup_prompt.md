---
name: task-followup
description: Create a concise draft for an Issue Tracker task description
allow_implicit_invocation: true
---

## Guidelines

Write a short, self-contained draft for an Issue Tracker task from the provided context. Include:

- A clear title and problem statement.
- **Product impact:** explain who is affected and how the change improves the product.
- High-level technical details: identify the affected components, required behavior, dependencies, and key constraints without prescribing low-level implementation.
- Verifiable acceptance criteria.

Never include private or sensitive data, including credentials, tokens, personal information, or absolute paths from a user's machine. When referencing source code, get the repository name with `basename "$(git rev-parse --show-toplevel)"` and use only that name with repository-relative paths.

Do not create tasks in Issue Tracker, your goal is to create draft markdown documents.

## Language

Use regular professionsl language for titles, like:
- Problem Statement
- Acceptance Criteria

Description text and content must be written as fellow dev communication style.
Do not overload text with professional jargon.
Avoid converstation filter.
