---
type: Decision Record
title: "0008: Query handling, first increment"
description: Split query handling in two. First exact lookups with a prefix filter and the paste action, then the fuzzy matcher and keyword search.
tags: [decision, query, scope]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T21:00:00Z" }
sources:
  - id: design
    resource: /design/query-handling.md
    title: Query handling
---

# Decision

The owner chose on 2026-12-12 to build query handling in two increments:

1. **A (done):** listing sheets and their entries by exact name, a case-insensitive prefix filter on sheet names, and the paste action (Copy to Clipboard with auto-paste and the "pasted" notification).
2. **B (done, [decision 0009](0009-matcher-behaviour.md)):** the fuzzy matcher, name filtering while typing, keyword search in one sheet and in all sheets.

Details are in [query handling](../design/query-handling.md).[^design]

# Context

The legacy filter is a third-party fuzzy scorer. Its exact scores are not worth copying, so the matcher has real design choices that deserve their own step. The prefix filter in A is a stand-in that B replaces.

# Consequences

- After A the workflow is usable end to end for browsing: pick a sheet, pick an entry, paste it.
- Searching does not work until B. Two queries show an inert "not implemented" notice.
- The prefix filter was temporary code and was removed in B.

[^design]: Query handling
