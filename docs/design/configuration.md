---
type: Architecture
title: Configuration
description: How the user sets the cheat sheet directory through Alfred's workflow configuration and how the binary reads it.
tags: [design, configuration, alfred]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T19:30:00Z" }
sources:
  - id: alfred-config
    resource: https://www.alfredapp.com/help/workflows/workflow-configuration/
    title: Alfred workflow configuration
  - id: legacy-architecture
    resource: /legacy/architecture.md
    title: Legacy architecture and Alfred wiring
---

# What the user does

Open the workflow in Alfred Preferences and click **Configure Workflow…**. The sheet directory is a **file picker** field labelled "Cheat sheet folder". It is required, has no default, and also accepts a pasted path. Alfred shows the same form when the workflow is imported.[^alfred-config]

This replaces the legacy `cf <path>` keyword, which pickled the path with a Python library.[^legacy-architecture] There is no `cf` keyword now. See [decision 0007](../decisions/0007-configuration-through-alfred-workflow-variable.md).

# How the binary reads it

Alfred passes each configuration field to the script as an environment variable named after the field's `variable`: `sheets_dir`. `internal/config.Load(getenv, homeDir)` reads it:

- Surrounding white space is trimmed.
- An empty value gives `ErrSheetsDirNotSet`.
- A leading `~` or `~/` is replaced by the home directory. Alfred's file picker returns a full path, so this only matters for a pasted path. `~user` and a `~` inside the path are left alone.

`Load` is pure: the caller passes `os.Getenv` and the home directory. Only `cmd/cheat` touches the environment.

# What the user sees

| Situation | Alfred shows |
| :-- | :-- |
| Variable empty | "Choose your cheat sheet directory", with the Configure Workflow hint |
| Directory missing, not a directory or unreadable | "Cannot read the cheat sheet directory", with the error and the path |
| Directory readable | "N cheat sheets found" with the directory. This placeholder stays until searching exists. |

Setup problems are result items, never a crash. Only a failure to write to stdout is an error.

# File picker filter

`filtermode` is 1, which makes the picker accept folders only. The values are 0 for files and folders, 1 for folders only and 2 for files only. The source is the picker definitions in Alfred's own bundled automation tasks (the "Folder" pickers use 1, the "Image" and "File" pickers use 2, the generic "Path" picker uses 0). A third-party document claimed 2 meant folders only, and trying it let the owner still select files. The owner checked the value 1 in Alfred 6 on 2026-12-12: the picker accepts folders only, and the chosen folder is read (`cheat tar` reports the sheet count).

[^alfred-config]: Alfred workflow configuration
[^legacy-architecture]: Legacy architecture and Alfred wiring
