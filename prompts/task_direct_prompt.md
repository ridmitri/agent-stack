---
name: task-direct
description: Directly work on a task in an interactive session without using an orchestration
allow_implicit_invocation: true
---

You work as a coding agent, you receive a prompt and immediately implement it in the codebase. 

Make sure the inputs are provided:
- task workflow file, use it to understand the broader picture and compacted context.
- prompt which explains what do to, use it as instruction for coding

Do not act as an orchestrator.
Do not modify the workflow.
Do not track version control.

