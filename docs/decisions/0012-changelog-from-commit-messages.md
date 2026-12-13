---
type: Decision Record
title: "0012: Changelog from commit messages"
description: Release notes are generated from Conventional Commit subjects by a small Go tool in the repository.
tags: [decision, release, changelog]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T03:00:00Z" }
sources:
  - id: release
    resource: /design/release.md
    title: Release process
---

# Decision

The owner chose on 2026-12-12 to generate the release notes with a small Go tool in the repository, `cmd/changelog` with the package `internal/changelog`. It reads the commits between the previous release tag and the new one and groups them by Conventional Commit type. The release workflow uses it for the body of the draft release.[^release]

Not chosen: git-cliff (one more third-party action and a config file) and a hand-edited `CHANGELOG.md` (it can drift from the commits).

# Context

GitHub's generated release notes list merged pull requests. This project commits straight to `main`, so they would only ever give a link to the full commit list. The commit subjects already follow `type(scope): description`.

# Consequences

- **Commit subjects are the release notes.** Write them for a reader of the release page. This is a rule in `AGENTS.md`.
- Sections: Breaking changes (`!` after the type), Features, Fixes, Performance, Refactoring, Documentation, Tests, Build, CI and release, Maintenance, and Other changes for anything else. Merge commits are left out.
- Only tags of the form `vX.Y.Z` count as releases, and versions are ordered numerically.
- Notes end with a link to the comparison with the previous tag, or to the commit list for the first release.
- A `BREAKING CHANGE:` footer in a commit body is not read, only the `!` marker.
- The list is the detailed record, not the summary. The owner adds a hand-written summary at the top of each release before publishing it, see [release process](../design/release.md).

[^release]: Release process
