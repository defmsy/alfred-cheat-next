---
type: Decision Record
title: "0006: Sheet discovery behaviour"
description: Same-name sheets merge, non-text and backup files are skipped, hidden files stay skipped and symbolic links are followed.
tags: [decision, discovery, compatibility]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T18:30:00Z" }
sources:
  - id: design
    resource: /design/sheet-discovery.md
    title: Sheet discovery
  - id: quirks
    resource: /legacy/known-quirks.md
    title: Legacy quirks and bugs
---

# Decision

The owner chose these on 2026-12-12 after seeing the legacy behaviour:

1. **Same name in different directories:** merge into one sheet, entries in walk order.
2. **Hidden files and directories:** skipped, as in legacy.
3. **Files that are not sheets:** skip files whose names end in `~`, `.swp` or `.bak`, and files that are not valid UTF-8 text.
4. **Symbolic links:** follow them, with a loop guard.

The agent added three small rules inside that scope: files over 1 MiB are not sheets, a dangling link is ignored, and a file containing a NUL byte is not text. The details are in [sheet discovery](../design/sheet-discovery.md).[^design]

# Context

Legacy listed both files but silently used only the last one it walked, and treated every file as a sheet, including backups and binaries.[^quirks] These are quirks 2 and 8.

# Consequences

- A user who kept two `tar` files in different directories now sees the entries of both. A user who relied on one shadowing the other will see more entries than before.
- A sheet directory can safely hold images or backups next to the sheets.
- A text file with a name ending in `~`, `.swp` or `.bak` can no longer be a sheet.

[^design]: Sheet discovery
[^quirks]: Legacy quirks and bugs
