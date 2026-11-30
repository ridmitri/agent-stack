---
name: pw-new
description: Open a URL in a new anonymous Chrome browser via playwright-cli
---

# Open URL with playwright-cli in anonymous Chrome

## Inputs

1. URL.
2. Task for the actions on the web page.

## Operation Guide

Load playwright-cli skill 

Use `playwright-cli` to open the URL in a new anonymous Chrome browser.

```bash
playwright-cli open --browser=chrome
playwright-cli goto "<URL>"
playwright-cli screenshot
```

- Your task is to __open the URL using playrwight cli__

## Stop condition

If the url can not be opened or respond with status other than 200, stop and report the issue.

## Expected behavior

1. Open a browser
2. Use `playwright-cli` to complete the task

