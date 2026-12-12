---
type: Decision Record
title: "0001: Rewrite in Go"
description: The archived Python workflow is rebuilt as a Go binary, in a new repository.
tags: [decision, language]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-overview
    resource: /legacy/overview.md
    title: Legacy overview
---

# Decision

Build alfred-cheat-next in Go, in its own repository, keeping the legacy sheet format and query grammar.

# Context

The original is archived, needs a separate Python 3 install on recent macOS (its README warns about it), and vendors a 6,000-line library for a job that is about 250 lines of own code.[^legacy-overview] The owner prefers Go for tooling.

# Consequences

- One static binary: no runtime dependency, faster start per keystroke.
- Fuzzy matching and Alfred feedback output must be written, because Alfred-Workflow is not available. See [query grammar](../legacy/query-grammar.md).
- Existing sheets keep working because the [sheet format](../legacy/sheet-format.md) is preserved.
- The legacy [quirks](../legacy/known-quirks.md) become explicit choices instead of inherited behaviour.

# Open

- Alfred version support (3, 4, 5) and workflow packaging.
- Where the sheet directory setting is stored.

[^legacy-overview]: Legacy overview
