---
type: Known Issues
title: Legacy quirks and bugs
description: Bugs and oddities found in the legacy code, to fix or preserve deliberately in the rewrite.
tags: [legacy, bugs]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-code
    resource: https://github.com/wayneyaoo/alfred-cheat
    title: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
    author: "human:wayneyaoo"
---

Each item says what the legacy does. The decision (fix or keep) is open until a decision record says otherwise. Quirks 3 and 11 are fixed in the rewrite ([decision 0005](../decisions/0005-sheet-parser-behaviour.md)), and so are 2 and 8 ([decision 0006](../decisions/0006-sheet-discovery-behaviour.md)) 12 ([decision 0009](../decisions/0009-matcher-behaviour.md)) and 1 ([decision 0010](../decisions/0010-open-in-editor-with-system-default-app.md)).

| # | Quirk | Where |
| :-- | :-- | :-- |
| 1 | **Fixed (0010).** In global search (`-s`), the `cmd` "open in editor" modifier gets `arg=None`, because it looks up the sheet by a `None` name. Opening the file does nothing. Entries do not carry their sheet of origin. | `lib/options.py`, `searchInSheetByKeyword` |
| 2 | **Fixed (0006).** Duplicate sheet names across directories: the sheet list holds both, the name-to-path map keeps only the last file walked. Which one wins depends on directory order. | `lib/parser.py`, `_enumAvailableSheets` |
| 3 | **Fixed (0005).** `#` is removed everywhere in a comment, so `# use C# here` loses the second `#`. | `lib/parser.py`, `__parseSheet` |
| 4 | A one-line entry is dropped silently. There is no way to see which part of a sheet failed to parse. | `lib/parser.py`, `__parseSheet` |
| 5 | With two tokens the sheet name must match exactly: `cheat tar foo` where the sheet is `tarball` gives "Cheat sheet not found.", with no fuzzy fallback. | `cheat.py`, `Options.searchInSheetByKeyword` |
| 6 | `--search` or `-s` alone shows a placeholder hint item until a keyword is typed. | `cheat.py` |
| 7 | Every query re-reads and re-parses every sheet from disk (global search reads all of them). Fine for small sets, slow for large ones. | `lib/parser.py` |
| 8 | **Fixed (0006).** Files of any type in the base directory are treated as sheets, including binaries and editor backups (`*~`, `*.swp`). | `lib/parser.py` |
| 9 | `Config.validate()` mutates the stored path (expands `~`) as a side effect of validating. | `lib/config.py` |
| 10 | The workflow's `info.plist` version (`1.2.1`) lags the `version` file (`1.2.2`). | repo root |
| 11 | **Fixed (0005).** A whitespace-only line does not separate entries (only `\n\n` does), so entries merge silently. See [sheet format](sheet-format.md). | `lib/parser.py` |
| 12 | **Fixed (0009).** Entries below a score of 50 are hidden, and the substring score falls with the length of the text, so a short word may not find a long entry. | `lib/parser.py`, `Parser.filter` |
