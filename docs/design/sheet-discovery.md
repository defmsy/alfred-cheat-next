---
type: Architecture
title: Sheet discovery
description: How internal/library finds the cheat sheet files under the configured directory, which files it accepts and how same-name files combine.
tags: [design, discovery, filesystem, go]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T18:30:00Z" }
sources:
  - id: legacy-format
    resource: /legacy/sheet-format.md
    title: Legacy cheat sheet format
---

# Scope

`library.Discover(root)` walks the sheet directory, reads each accepted file through the [sheet parser](sheet-parser.md) and returns `[]Sheet`, sorted by name. A `Sheet` has a `Name`, the `Files` it comes from and its parsed `Entries`. Reading the setting that holds `root` and choosing the sheet for a query come in later increments. Legacy behaviour is in [sheet format](../legacy/sheet-format.md).[^legacy-format]

# Rules

1. The walk is depth first. Entries are sorted by name in each directory. This is the "walk order".
2. Names that start with `.` are skipped, files and directories alike.
3. A sheet is named after its file. Directories only organize: `net/scan/nmap` is the sheet `nmap`.
4. Files with the same name merge into one sheet. `Files` and `Entries` follow walk order.
5. A file is not a sheet if its name ends in `~`, `.swp` or `.bak`, if it is larger than 1 MiB, or if its content is not valid UTF-8 or contains a NUL byte. It is skipped without an error.
6. A sheet with no entry (an empty file, or one with only single lines) is still a sheet.
7. Symbolic links to files and to directories are followed. Each real directory is walked once, so a link loop ends and a directory reachable by two links is not read twice. A link that points to nothing is ignored.
8. Any other failure fails the whole call with the path in the error: a missing or unreadable root, an unreadable directory or an unreadable file that passed the name checks.

# Differences from the legacy discovery

| Case | Legacy | Now |
| :-- | :-- | :-- |
| Same name in two directories | Both listed, the last walked wins, silently | Merged ([decision 0006](../decisions/0006-sheet-discovery-behaviour.md)) |
| Editor backups, binaries, images | Treated as sheets | Skipped ([decision 0006](../decisions/0006-sheet-discovery-behaviour.md)) |
| Hidden files and directories | Skipped | Skipped (kept) |
| Symbolic links to directories | Followed | Followed, with a loop guard |
| Walk order | Operating system order | Sorted by name, so results are stable |
| Dangling link | Error from `open()` on a later read | Ignored |

# Structure

`Discover` composes `findSheetFiles` (the `walker`), `readSheetFile` and `groupByName`. `groupByName`, `isHidden`, `isBackup` and `isText` are pure. File system access is confined to `files.go`. The package tests use real temporary directories, because link handling cannot be faked with an in-memory file system.

# Not done

- Every call reads and parses every accepted file (legacy quirk 7). This is cheap for a few hundred small files, since the binary starts fresh per query anyway. Add an index only if it becomes measurable.
- `Entries` do not record their file, so a global search result cannot yet open its sheet (legacy quirk 1). Add the file to the entry when the open-in-editor action is built.
- One unreadable file fails the whole listing. A per-file warning may be better. Decide when the error items are designed.

# Tests

Table and scenario tests cover each rule: names and sorting, flattening, merge order, empty sheets, every skipped kind of file, the exact size limit, links to files and directories, a dangling link, a loop, one directory behind two links, an unusable root and an unreadable file. Disabling the loop guard makes two tests fail, which was checked by hand.

[^legacy-format]: Legacy cheat sheet format
