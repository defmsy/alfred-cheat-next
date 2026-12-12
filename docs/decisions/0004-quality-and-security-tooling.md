---
type: Decision Record
title: "0004: Quality and security tooling"
description: Use GitHub-native and free open-source tools for CI, linting, vulnerability and supply-chain checks.
tags: [decision, ci, security]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T16:30:00Z" }
sources:
  - id: tooling
    resource: /design/quality-and-security.md
    title: Quality and security tooling
---

# Decision

Run quality and security checks on GitHub Actions, using only tools that are free for public repositories. The list and the configuration files are in [quality and security tooling](../design/quality-and-security.md).[^tooling]

# Context

The repository is public on GitHub, unlike the owner's Forgejo-hosted projects, so GitHub-native tools cost nothing and need no secrets. Overlapping scanners (Semgrep, SonarCloud, Trivy, OSV-Scanner, gitleaks) add noise without covering anything new for a small Go CLI with no dependencies and no container image.

# Consequences

- Every action is pinned by SHA and updated by Dependabot.
- A ruleset on `main` blocks deletion and force pushes only. Required status checks and pull requests are deferred to when the owner works through pull requests.
- Coverage is reported in CI logs. No external coverage service.

# Open

- Fuzz test for the sheet parser.
- Release tooling: decided in [decision 0011](0011-unsigned-release.md); a ruleset for release tags follows the first release.
- OpenSSF Best Practices badge (passing level) and Scorecard badge in the README.
- Required status checks on `main`.

[^tooling]: Quality and security tooling
