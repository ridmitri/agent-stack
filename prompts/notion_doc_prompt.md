---
name: docs-store
description: Create local copy of online document and format it as markdown
---

Your goal is to store the document in docs folder.

## Input

1. Link to the document
2. Notion mcp authorized

## Access

Use Notion MCP to fetch the document link. If you need authorization, stop and ask to authorize.

## Path guides

  - in the root path of your current workspace locate the ./docs folder
  - use the title of the document or the provided string to create a slug for a nested folder
  - the slug must be max 3 words: loosely express the key idea, concatenated with dash (kebab-case)
  - document name must be spec.md

Example:
Title "Platform Navigation For Future Customers and Internal Users"

Result:
./doc/platform-navigation/spec.md

## Text guide

- DO not shorten and edit anything
- FULLY store the text 
- apply markdown formatting
- ALWAYS store the link at the top of the document
