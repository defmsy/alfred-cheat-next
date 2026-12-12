---
type: Architecture
title: Query handling
description: How the text typed after the cheat keyword becomes Alfred items.
tags: [design, query, alfred]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T21:00:00Z" }
sources:
  - id: grammar
    resource: /legacy/query-grammar.md
    title: Legacy query grammar
  - id: alfred-json
    resource: https://www.alfredapp.com/help/workflows/inputs/script-filter/json/
    title: Alfred Script Filter JSON format
---

# Flow

`cmd/cheat` reads the [configuration](configuration.md), runs [sheet discovery](sheet-discovery.md), then `query.Parse` and `results.Build`. Setup problems (no folder chosen, unreadable folder) become one inert item. The grammar is the legacy one.[^grammar]

| Package | Job | I/O |
| :-- | :-- | :-- |
| `internal/query` | Splits the text once at the first space into a first word and the rest. Gives a `Query` of one kind: `ListSheets`, `FindSheet`, `SearchSheet` or `SearchAll`. | none |
| `internal/results` | Turns a `Query` and the sorted `[]library.Sheet` into `alfred.Response`. | none |
| `cmd/cheat` | Wires configuration, discovery, query and results to stdout. | yes |

# What works

Since increment B, searching works through the [matcher](matcher.md). The table below lists the original increment A behaviours; the rows for a non-exact word and for keyword searches changed.

| Query | Result |
| :-- | :-- |
| empty | Every sheet: name as title, entry count as subtitle, Tab completes the name. No sheets: notice "No cheat sheets found". |
| `tar`, an exact sheet name (case-sensitive) | Its entries: command as title, comment as subtitle. Enter pastes the command. Cmd+C copies it, Cmd+L shows command and comment in Large Type. No entries: notice "Empty cheat sheet". |
| `ta`, not a sheet name | Sheets whose name matches it, best first (prefix, words, scattered letters). None: notice "Cheat sheet not found." |
| `-s` or `--search` alone | Hint "Globally searching for ...?" |
| `tar xz` | Entries of `tar` that match `xz`, best first. None: notice "Not found". Unknown sheet: "Cheat sheet not found." |
| `-s xz` | Entries of every sheet that match `xz`, best first, with the sheet name in the subtitle. |

A notice has no `arg`, so Alfred cannot action it.[^alfred-json] An exact name wins over a longer one: with sheets `tar` and `tarball`, `tar` shows the entries of `tar` and `tarball` is reached by Tab completion, as in the legacy workflow.

# Open in editor

Every item has a Cmd modifier, "Open in editor", with the sheet file as its argument. The Script Filter has a second connection for Cmd to an **Open File** action with the default application. Entries open their own file, sheet-list items open the first file of the sheet. See [decision 0010](../decisions/0010-open-in-editor-with-system-default-app.md).

# Paste action

The Script Filter connects to two Alfred objects, as in the legacy workflow: **Copy to Clipboard** with auto-paste of `{query}` (the item's `arg`, which is the command), and a **notification** `command "<command>" pasted`. Dynamic placeholders are ignored in the clipboard object, so a command that contains text such as `{date}` is pasted as written.

Verified by the owner in Alfred 6 on 2026-12-12: `cheat` lists the sheets, `cheat test` lists its entries, Enter pastes the command into the terminal and shows the notification, and the command `# echo {date}` pasted as the literal text `{date}`. The `#` in that command was part of the test sheet: the last line of an entry is always the command, whatever it starts with.

# Differences from the legacy workflow

- The matcher differs from the legacy filter, see [matcher](matcher.md).
- No icons on notices.
- Open in editor works for global search too, unlike the legacy workflow.

[^grammar]: Legacy query grammar
[^alfred-json]: Alfred Script Filter JSON format
