---
type: Decision Record
title: "0010: Open in editor with the system default app"
description: Cmd+Enter opens the sheet file in the application macOS associates with it; entries remember their file.
tags: [decision, alfred, editor]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T00:30:00Z" }
sources:
  - id: quirks
    resource: /legacy/known-quirks.md
    title: Legacy quirks and bugs
  - id: query-handling
    resource: /design/query-handling.md
    title: Query handling
---

# Decision

The owner chose on 2026-12-12 to open sheets with the system default application, not a configurable editor field.

- Every item carries a Cmd modifier, "Open in editor", whose argument is a file path. The workflow connects Cmd+Enter to an **Open File** action with an empty "open with", so macOS decides the application.
- An entry opens the file it was read from, so with merged same-name sheets each entry opens its own file ([decision 0006](0006-sheet-discovery-behaviour.md)).
- A sheet in the sheet list opens its first file (the first in walk order).
- This fixes legacy quirk 1: in global search the legacy modifier passed no path.[^quirks]

Details are in [query handling](../design/query-handling.md).[^query-handling]

# Verified

The owner checked in Alfred 6 on 2026-12-12 that Cmd+Enter opens the sheet file from an entry in a sheet, from a global search result and from the sheet list, and that plain Enter still pastes.

# Consequences

- Sheets usually have no file extension, so macOS opens them with TextEdit unless the user sets another application for that file with "Open With" in Finder. The check on this machine: `~/.cheat/test` has the type `public.data` and maps to TextEdit.
- The user cannot choose one editor for all sheets. A configurable editor field stays a possible later increment.
- A sheet-list item with several files opens only the first one.
- The empty-sheet notice has no modifier, so an empty sheet cannot be opened from Alfred.

[^quirks]: Legacy quirks and bugs
[^query-handling]: Query handling
