---
type: Decision Record
title: "0002: MIT license"
description: The repository is MIT licensed, copyright Jean-Luc Mounsamy.
tags: [decision, license]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T15:20:00Z" }
sources:
  - id: legacy-overview
    resource: /legacy/overview.md
    title: Legacy overview
---

# Decision

License the repository under MIT, with copyright (c) 2026 Jean-Luc Mounsamy (personal, not MSY Tech Inc.). The file is [`LICENSE`](../../LICENSE).

# Context

The owner chose MIT over Apache-2.0, GPL-3.0 and no license. It matches the archived original, which is also MIT.[^legacy-overview] No legacy code is copied into this repository, so the original license does not bind it. The README still credits the original author.

# Consequences

- Anyone may use, modify and redistribute the code, keeping the copyright notice.
- There is no patent grant (Apache-2.0 would add one). Accepted.
- The docs bundle follows the repository: `docs/index.md` declares `license: MIT`.

[^legacy-overview]: Legacy overview
