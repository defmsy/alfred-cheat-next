---
type: Decision Record
title: "0005: Sheet parser behaviour"
description: The parser keeps a # inside comments and treats white-space-only lines as blank, which fixes two legacy quirks.
tags: [decision, parser, compatibility]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T17:30:00Z" }
sources:
  - id: quirks
    resource: /legacy/known-quirks.md
    title: Legacy quirks and bugs
---

# Decision

1. Only the leading `#` characters of a comment line are removed. A `#` elsewhere in the comment is kept.
2. A line that holds only spaces or tabs counts as a blank line and separates entries.

The owner chose both on 2026-12-12 after seeing the legacy behaviour and an example for each.

# Context

Legacy deleted every `#` in a comment, so `# use C# here` was shown as `use C here`. It also split entries only on an exactly empty line, so a line of invisible spaces silently merged two entries into one.[^quirks] These are quirks 3 and 11 in the list.

# Consequences

- Existing sheets keep working. A sheet can differ from its legacy display only if it relied on one of these two bugs: a `#` in the middle of a comment, or a white-space-only line used inside an entry.
- Results can differ from the legacy workflow's for such sheets. This is accepted.
- The other quirks stay open. See [known quirks](../legacy/known-quirks.md).

[^quirks]: Legacy quirks and bugs
