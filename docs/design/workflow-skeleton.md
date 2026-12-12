---
type: Architecture
title: Workflow skeleton
description: Layout, Alfred wiring, build and packaging of the first Go increment, which only proves the workflow runs.
tags: [design, alfred, go, packaging]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T15:45:00Z" }
sources:
  - id: alfred-json
    resource: https://www.alfredapp.com/help/workflows/inputs/script-filter/json/
    title: Alfred Script Filter JSON format
  - id: alfred-script-filter
    resource: https://www.alfredapp.com/help/workflows/inputs/script-filter/
    title: Alfred Script Filter input
---

# What exists

A Script Filter workflow that runs a Go binary. This document covers the layout, the Alfred wiring and the packaging. What the binary answers is in [query handling](query-handling.md). The legacy behaviour it will grow into is in [query grammar](../legacy/query-grammar.md) and [sheet format](../legacy/sheet-format.md).

# Layout

| Path | Role |
| :-- | :-- |
| `cmd/cheat/` | Entry point. `run(args, w)` builds the response, `main` only wires `os.Args` and stdout. |
| `internal/alfred/` | Types and encoder for the Script Filter JSON.[^alfred-json] |
| `workflow/info.plist` | Alfred workflow definition: one Script Filter, no outputs yet. |
| `Makefile` | `vet`, `test`, `build` (native, `bin/`), `package` (universal binary and zip, `dist/`). |

# Alfred wiring

- One **Script Filter**, keyword `cheat`, argument optional, bundle id `me.mounsamy.alfred-cheat-next`, connected to **Copy to Clipboard** (auto-paste) and a notification, and, for Cmd, to **Open File**. See [query handling](query-handling.md).
- Inline bash script `./cheat "$1"` with `scriptargtype` 1 (input as argv). Alfred prefers argv over `{query}` because it needs no escaping.[^alfred-script-filter] Scripts run from the workflow folder, so the binary sits next to `info.plist`.
- The workflow configuration has one field, the sheet directory. See [configuration](configuration.md).
- "Alfred filters results" is off: the Go code does its own matching, as the legacy workflow did.
- An item without `arg` cannot be actioned, which is how the placeholder item stays inert.[^alfred-json]
- The keyword is the same as the legacy workflow's (`cheat`). Do not enable both at once.

# Build and package

`make package` cross-compiles `darwin/arm64` and `darwin/amd64` with `CGO_ENABLED=0`, joins them with `lipo` into one universal `cheat`, lints the plist with `plutil` and zips both files into `dist/alfred-cheat-next.alfredworkflow`. The zip keeps the executable bit. The universal binary is about 7.8 MB with the standard library only.

# Verified and not verified

- Verified: `go vet`, `go test -race`, `plutil -lint`, the zip contents and permissions, and running the unpacked `./cheat "$1"` under bash from its folder.
- Verified by the owner (2026-12-12, Alfred 6): the `.alfredworkflow` imports, and typing `cheat tar` shows the placeholder item with the query in its subtitle. The package was built and opened locally, so it carried no download quarantine flag.
- Not verified: other Alfred versions, and a package downloaded from a release.
- Not handled yet: code signing and notarization. A binary downloaded from a release may be quarantined by macOS. See [decision 0003](../decisions/0003-workflow-wiring-and-packaging.md).

[^alfred-json]: Alfred Script Filter JSON format
[^alfred-script-filter]: Alfred Script Filter input
