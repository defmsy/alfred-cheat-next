---
type: Architecture
title: Quality and security tooling
description: Free tools that check code quality and security on this public repository, what each one covers and where it is configured.
tags: [design, ci, security, quality]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T16:30:00Z" }
sources:
  - id: bp-criteria
    resource: https://www.bestpractices.dev/en/criteria
    title: OpenSSF Best Practices criteria
---

# Tools

| Tool | Covers | Configured in |
| :-- | :-- | :-- |
| `go vet`, `go test -race` with coverage | Correctness, data races | `ci.yml`, `make all` |
| golangci-lint v2 (default set plus errorlint, gosec, misspell, revive, unconvert, bodyclose; gofmt and goimports) | Style, bugs, common security patterns | `.golangci.yml`, `ci.yml`, `make lint` |
| govulncheck | Known Go vulnerabilities that the code actually calls | `ci.yml`, `make vuln` |
| CodeQL (Go) | Data-flow security analysis, results in the Security tab | `codeql.yml` |
| Dependency review | Blocks pull requests that add a vulnerable dependency (moderate and above) | `dependency-review.yml` |
| Dependabot | Version updates for `gomod` and `github-actions`, plus security updates | `.github/dependabot.yml`, repository settings |
| OpenSSF Scorecard | Public score of repository practices | `scorecard.yml` |
| GitHub secret scanning with push protection | Leaked credentials | Repository settings |
| Private vulnerability reporting | A private channel for reports | Repository settings, `SECURITY.md` |

# Rules for workflows

- Every action is pinned to a commit SHA with the version in a trailing comment. Dependabot updates both.
- Top-level `permissions` is `contents: read`. A job asks for more only where it needs it (`security-events`, `id-token`).
- `actions/checkout` runs with `persist-credentials: false`.
- `make actionlint` checks the workflow files. Run it after editing one.
- Tool versions in the `Makefile` and in `ci.yml` must match.

# Repository settings

- Dependabot alerts and security updates, secret scanning, push protection and private vulnerability reporting are enabled.
- A ruleset on `v*` tags blocks deleting and updating release tags. A ruleset on `main` blocks deletion and force pushes. It does not require pull requests or status checks, because the project is solo and pushes to `main` directly. Add required checks when the owner starts using pull requests.
- `.github/CODEOWNERS` assigns every path to `@defmsy`. It only takes effect once a ruleset requires code owner review, which is not the case yet.

# Not set up

- Coverage services (Codecov, Coveralls): CI prints the total coverage instead.
- Release signing: not done on purpose, see [decision 0011](../decisions/0011-unsigned-release.md). SBOM and build provenance are produced by the [release process](release.md).
- OpenSSF Best Practices badge: the passing level fits this setup. Silver needs 80% coverage and documented governance.[^bp-criteria] Gold needs two unassociated contributors, so it is out of reach for a solo project.

# Verified

Before the first push: `golangci-lint` 0 issues, `govulncheck` no vulnerabilities, `actionlint` clean, YAML parses.

On GitHub (2026-12-12): CI, CodeQL, Dependency Graph and Scorecard succeed. The first CI run failed in govulncheck because `go 1.27` let the runner use Go 1.27.4, which has GO-2026-7038 in `encoding/json`. `go.mod` now pins 1.27.5, which fixed it. CI coverage is 75.0% of statements.

First Scorecard result: 6.6 out of 10. Full marks on Security-Policy, SAST, Token-Permissions, Pinned-Dependencies, Vulnerabilities, Dependency-Update-Tool, License and Dangerous-Workflow. Zero on Code-Review, Contributors, Maintained (the repository is new), CII-Best-Practices and Fuzzing. Branch-Protection is 3 because the ruleset requires neither pull requests nor checks. The Scorecard SARIF opens 5 alerts in the Security tab for the low checks. These are expected, not defects.

[^bp-criteria]: OpenSSF Best Practices criteria
