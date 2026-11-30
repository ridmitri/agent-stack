---
name: task-loop
description: Loop over the plan tasks using subagent
allow_implicit_invocation: true
---

# Loop 

## Environment

**Project**: changes and 

**Task folder**: the dedicated task folder in the .work directory inside the project
  - contains artifacts for spec driven development such as: plan.md, research.md, spec.md
  - contains support materials: screenshots (s1.png, s2.png, etc..), sample payloads (sample.json, req_1.json, etc..)

Before implementation modifies source files, load the `but` skill fully and complete its Mandatory Workspace Preflight. This applies to resumed iterations. A conflict, resolution state, incompatible stack, or unsafe update is a hard stop requiring user handover without recovery attempts.

## Operation guideline

1. Run a subagent per task listed in the provided plan. 
	- use the agent provided by the prompt, e.g. `clanker`, `worker` or `engineer`. If no agent is provided, use `worker`
	- plan can be a reference to markdown document
	- if nothing if referenced use plan.md in the **task folder**

2. Sub agents must run sequantially
3. After the task is done, do the check up:
	- the task must be checked off in the plan
	- changes must be commited with detailed message
3. Run until all tasks are checked off
