---
type: Architecture
title: Release process
description: How a version tag becomes a draft GitHub release with a checksummed, attested and SBOM-described .alfredworkflow, and what an unsigned release means for users.
tags: [design, release, supply-chain]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T02:00:00Z" }
sources:
  - id: attest
    resource: https://github.com/actions/attest
    title: actions/attest
---

# Flow

Pushing a tag `vX.Y.Z` runs `.github/workflows/release.yml` on a macOS runner (the package needs `lipo` and `plutil`):

1. Check that the tagged commit is on `main`.
2. `go vet` and `go test -race`.
3. `make package VERSION=X.Y.Z`, which writes the version into the workflow's `info.plist`, then rename the file to `alfred-cheat-next-X.Y.Z.alfredworkflow`.
4. `checksums.txt` with the SHA-256 of the package.
5. `sbom.spdx.json`: an SPDX SBOM of the source tree (`go.mod`), made by Syft through `anchore/sbom-action`.
6. Two Sigstore-signed attestations on the package, through `actions/attest`: SLSA build provenance, and the SBOM.[^attest]
7. A **draft** release with generated notes and the three files. The owner publishes it.

The workflow needs `contents: write`, `id-token: write` and `attestations: write`, only in this job. The tag is passed to scripts through an environment variable, never interpolated into them. The release is created with the preinstalled `gh` CLI, so no third-party action touches the token. Actions are pinned by SHA.

# What users do

The README's Install section: download the three files, check `checksums.txt` and `gh attestation verify`, clear the quarantine flag on the download, import it, choose the folder.

# Why the quarantine step exists

The binary is not signed with a Developer ID or notarized (decision [0011](../decisions/0011-unsigned-release.md)). It has only the ad-hoc signature the Go linker adds. Tested on 2026-12-12 on this machine:

| Package | Result |
| :-- | :-- |
| Quarantine flag on the download, then imported into Alfred | Alfred copies the flag onto the installed `cheat`. Running it is **`Killed: 9`**. `spctl` says "rejected". |
| Flag removed from the installed binary | It runs. |
| Flag removed from the download before importing | The installed binary has no flag and runs. |

The flag was set by hand to look like a browser download, so a real download is likely but not proven to behave the same.

# Not verified

- The release workflow has not run yet. Its first run is the first tag.
- Syft's SBOM of the source tree and the attestations are untested.
- Builds are not reproducible bit for bit: the zip holds file timestamps.

# Plan for the first tag

1. Push `v0.1.0`. If the workflow fails, delete the tag and the draft release, fix and push again. There is no tag ruleset yet.
2. Check the draft: three files, notes, `gh attestation verify` on the downloaded package, and an import into Alfred following the README.
3. Publish it, then add a ruleset that blocks deleting and updating `v*` tags.

[^attest]: actions/attest
