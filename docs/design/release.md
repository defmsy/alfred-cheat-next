---
type: Architecture
title: Release process
description: How a version tag becomes a draft GitHub release with a checksummed, attested and SBOM-described .alfredworkflow, and what an unsigned release means for users.
tags: [design, release, supply-chain]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T02:00:00Z" }
sources:
  - id: bp-criteria
    resource: https://www.bestpractices.dev/en/criteria/0
    title: OpenSSF Best Practices passing criteria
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
7. Release notes from `go run ./cmd/changelog`: the commits since the previous release tag, grouped by type, with a comparison link ([decision 0012](../decisions/0012-changelog-from-commit-messages.md)).
8. A **draft** release with these notes and the three files. The owner publishes it.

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

# First run (v0.1.0, 2026-12-12)

The workflow passed on the first try. The draft release has the three files. Its first notes were only GitHub's changelog link, because GitHub lists pull requests and there were none; they were replaced by the generated changelog afterwards. Checked on the downloaded files:

- `shasum -a 256 -c checksums.txt` passes.
- `gh attestation verify` passes. The provenance attestation names the signer `defmsy/alfred-cheat-next/.github/workflows/release.yml@refs/tags/v0.1.0`, and the SBOM attestation verifies too. On a pipe or script the command prints nothing and returns 0; in a terminal it prints a success message.
- The SBOM is SPDX 2.3 with 25 packages: the Go standard library 1.27.5, `golang.org/x/text` v0.45.0, and the GitHub Actions the workflows use. Syft scans the workflow files, so the actions appear next to the Go modules.
- The unpacked package has `info.plist` version `0.1.0` and a universal binary with the ad-hoc signature. It runs and answers a query.
- The binary is identical to one built locally with the same Go version (same SHA-256), because the build uses `-trimpath` and no cgo. The zip is not identical, because it holds file timestamps.

# Release notes

The generated list of commit subjects is the detailed record, but it is not a summary. The OpenSSF Best Practices criteria[^bp-criteria] ask for a human-readable summary of the major changes and say that release notes must not be the raw output of a version control log. So, before the owner publishes a draft, they put a short summary at the top, written by hand:

1. One to three sentences on what changes for users.
2. What an upgrade needs: re-import the package, a changed or new setting, a removed behaviour. Say "Nothing" if that is the case.
3. Every fixed vulnerability that has a public identifier (CVE, GHSA or a Go vulnerability number such as GO-2026-7038), or the line "No known security fixes."

The agent can draft this summary from the generated list. The owner edits and publishes.

# Published

The owner published v0.1.0 on 2026-12-12. Its notes got the hand-written summary afterwards (edited on the published release; the tag, the assets, the checksum and the attestation are unchanged). A ruleset, `protect-release-tags`, now blocks deleting and updating `v*` tags. The README's Install steps were then run against the public release: download with `curl`, set the quarantine flag by hand, `shasum -a 256 -c`, `gh attestation verify` (exit 0), `xattr -d com.apple.quarantine`, then import. Alfred showed version 0.1.0, the installed binary had no quarantine flag, and it answered a query.

# Not verified

- A real browser download. The quarantine behaviour was tested with a flag set by hand.

# Release checklist

1. Push `vX.Y.Z` on a commit that is on `main`, only when the owner asks. The tag cannot be moved or deleted afterwards, so a bad release needs a new version: delete the release, not the tag, or ask the owner to lift the ruleset.
2. Check the draft as above, and have the owner write a short summary at the top of the notes before publishing (see "Release notes" below).

[^attest]: actions/attest
[^bp-criteria]: OpenSSF Best Practices passing criteria
