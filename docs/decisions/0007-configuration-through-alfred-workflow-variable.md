---
type: Decision Record
title: "0007: Configuration through an Alfred workflow variable"
description: The sheet directory is a field of Alfred's workflow configuration, passed to the binary as an environment variable.
tags: [decision, configuration, alfred]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T19:30:00Z" }
sources:
  - id: design
    resource: /design/configuration.md
    title: Configuration
---

# Decision

Store the sheet directory as a field of the workflow configuration (`userconfigurationconfig` in `info.plist`, variable `sheets_dir`). Alfred keeps the value in its own preferences and gives it to the binary as an environment variable. The owner chose this on 2026-12-12 over a small file in the workflow data directory.

Details are in [configuration](../design/configuration.md).[^design]

# Consequences

- No settings file, no write path and no serialization code in the binary.
- Alfred shows the setting in the workflow's Configure form and asks for it on import. It survives workflow updates.
- The legacy `cf` keyword is dropped. Users who relied on typing `cf <path>` use the Configure form instead.
- The binary cannot change the setting itself. Anything that must be stored later (for example a recent-sheets list) needs a different mechanism and its own decision.
- `sheets_dir` in `internal/config` and in `workflow/info.plist` must stay identical.

[^design]: Configuration
