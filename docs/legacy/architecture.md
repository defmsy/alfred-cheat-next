---
type: Architecture
title: Legacy architecture and Alfred wiring
description: Modules, call graph and Alfred workflow graph of the Python implementation.
tags: [legacy, architecture, alfred]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-code
    resource: https://github.com/wayneyaoo/alfred-cheat
    title: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
    author: "human:wayneyaoo"
---

# Modules

| Module | Role |
| :-- | :-- |
| `cheat.py` | Search entry point. Loads stored config, builds `Parser` and `Options`, tokenizes the query, dispatches. |
| `config.py` | Configuration entry point. Validates the given path and stores it. |
| `lib/config.py` | `Config`: holds the sheet path, `validate()` checks it exists and expands `~`, `getPath()`. |
| `lib/parser.py` | `Parser`: enumerates sheets, parses them, filters entries. See [sheet format](sheet-format.md). |
| `lib/options.py` | `Options`: one method per query mode, builds Alfred result items, warning and hint helpers. See [query grammar](query-grammar.md). |
| `workflow/` | Vendored Alfred-Workflow: Alfred feedback, stored data, fuzzy filter, notifications. |

# Call graph (from the graphify graph)

```
cheat.main  -> Parser, Options, Config(stored)
config.main -> Config
Options     -> Parser (enumerate, list, searchInSheet, searchAcrossAll)
Parser      -> workflow.filter
```

`Parser` is the most connected node, then `Options`, then `Config`. There are no import cycles. The graph is a local artifact (`graphify-out/` in the legacy clone) and is not committed here.

# Alfred wiring (`info.plist`, bundle id `com.wayneyao.cheat`)

- **Script Filter**, keyword `cheat`, space-separated argument, runs `python3 cheat.py "{query}"` with `/opt/homebrew/bin:/usr/local/bin` added to `PATH`. Its output goes to **Copy to Clipboard** and a **Post Notification**.
- **Keyword** `cf` ("Configure your cheat sheet directory") feeds a **Run Script** action that runs `python3 config.py "{query}"`.

# Configuration storage

`config.py` pickles a `Config` object into the workflow's data store under the key `configuration` (Alfred-Workflow `store_data`). Saving overwrites the previous value and posts a notification: "Cheat sheets updated to <path>" or "The path doesn't exist".

# Design points to revisit in Go

- Python is invoked per keystroke, so start-up time dominates. A Go binary removes that cost.
- Pickled config couples the workflow to a Python library. Replaced by an Alfred workflow variable, see [decision 0007](../decisions/0007-configuration-through-alfred-workflow-variable.md).

[^legacy-code]: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
