---
type: Decision Record
title: "0011: Unsigned release with provenance"
description: Release unsigned, with checksums, an SBOM and GitHub build attestations, built from a tag by a workflow that creates a draft release.
tags: [decision, release, supply-chain, cost]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T02:00:00Z" }
sources:
  - id: design
    resource: /design/release.md
    title: Release process
---

# Decision

The owner chose on 2026-12-12:

- **Unsigned.** No Apple Developer ID and no notarization, which would cost 99 USD a year. This follows the owner's wish for tight expense control.
- **Makefile and GitHub Actions**, not GoReleaser: there is one artifact.
- **Draft releases.** The workflow creates a draft and the owner publishes it.
- **First version `v0.1.0`.**
- **README step for the quarantine flag.** The user clears the flag on the download before importing. The workflow does not remove it by itself, so no macOS safeguard is removed silently.

The mechanics are in [release process](../design/release.md).[^design]

# Consequences

- Install needs one terminal command. Users who skip it get a binary that macOS kills, and Alfred shows no results.
- Integrity rests on SHA-256 checksums and Sigstore attestations that the GitHub CLI verifies. This does not replace a signature that macOS itself trusts.
- If the number of users grows, or the quarantine step costs users, Developer ID signing and notarization can be added later as a new decision, and the README step goes away.
- The binary is reproducible (same Go version gives the same bytes); the zip is not, because of file timestamps.

[^design]: Release process
