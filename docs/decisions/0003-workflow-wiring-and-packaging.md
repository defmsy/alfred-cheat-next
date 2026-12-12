---
type: Decision Record
title: "0003: Workflow wiring and packaging"
description: Bundle id, keyword, argument passing and packaging of the Alfred workflow.
tags: [decision, alfred, packaging]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T15:45:00Z" }
sources:
  - id: skeleton
    resource: /design/workflow-skeleton.md
    title: Workflow skeleton
---

# Decision

- Go module path `github.com/defmsy/alfred-cheat-next`, targeting Go 1.27.5 or later. `go.mod` pins the patch level so CI never builds with a Go release that has a known standard-library vulnerability (GO-2026-7038 hit `encoding/json` in 1.27.4).
- Bundle id `me.mounsamy.alfred-cheat-next`, which differs from the legacy `com.wayneyao.cheat` so the two can be told apart. The Alfred keyword stays `cheat`.
- Alfred passes the query as argv (`./cheat "$1"`), not through `{query}` substitution.
- The workflow ships a single universal (arm64 + amd64) binary, built with `make package`. Standard library only for now.
- The plist is kept as XML in `workflow/info.plist` and checked with `plutil`. No icon yet, because the legacy icon is the original author's artwork.

# Consequences

Details are in the [workflow skeleton](../design/workflow-skeleton.md).[^skeleton]

- Existing legacy users must disable the old workflow before enabling this one.
- A dependency, a new Alfred object (for example Copy to Clipboard) or a different packaging tool needs its own decision record.

# Open

- Signing and notarization of released binaries: decided against for now, see [decision 0011](0011-unsigned-release.md).
- Minimum supported Alfred version. Only Alfred 6 is tested.
- Workflow icon.

[^skeleton]: Workflow skeleton
