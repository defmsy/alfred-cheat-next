---
type: Specification
title: Legacy query grammar
description: How the text typed after the cheat keyword selects a mode and produces Alfred results.
tags: [legacy, query, alfred]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-code
    resource: https://github.com/wayneyaoo/alfred-cheat
    title: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
    author: "human:wayneyaoo"
---

# Tokenizing

The query is the whole text after `cheat`. It is stripped and split once on the first space into at most two tokens: `<first> [<rest>]`. Empty tokens are dropped.[^legacy-code]

# Dispatch

| Query | Behaviour |
| :-- | :-- |
| (empty) | List all sheet names. |
| `--search` or `-s` alone | Hint item "Globally searching for ...?". |
| one token, exact sheet name | List every entry of that sheet. Empty sheet: hint "Empty cheatsheet". |
| one token, not an exact sheet name | Fuzzy-filter sheet names by that token. No match: warning "Cheat sheet not found." |
| `<sheet> <keyword>` | Fuzzy-search entries of that sheet. Unknown sheet: warning "Cheat sheet not found." |
| `--search <keyword>` or `-s <keyword>` | Fuzzy-search entries of every sheet. |

If no sheet directory is configured, the only result is a warning telling the user to run `cf <path>`.

# Matching

Entry search uses Alfred-Workflow's `filter` on the string `"<comment> <command>"`, with `min_score=50` and every match rule except "all characters in order" (`MATCH_ALL ^ MATCH_ALLCHARS`). Sheet-name filtering uses the library defaults. No results gives the warning "Not found".

The rewrite needs its own scorer. The exact scores are not worth copying: match the observable behaviour (prefix, word, initials and substring matches rank; scattered characters do not).

# Result items

For an entry: title is the command, subtitle is the comment, the pasted/copied argument is the command, and the large-text view shows `<command>\n\n<comment>`. The `cmd` modifier relabels the item "open in editor" and passes the sheet file path. For a sheet name: title is the name, Tab autocompletes it, `cmd` opens the file.

Pressing Enter sends the command to the clipboard and pastes it into the frontmost app. Alfred then shows a notification `command "<query>" pasted`.

[^legacy-code]: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
