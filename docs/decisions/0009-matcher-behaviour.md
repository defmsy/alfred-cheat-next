---
type: Decision Record
title: "0009: Matcher behaviour"
description: Own fuzzy matcher with accent folding through golang.org/x/text, no score threshold, scattered letters for sheet names only, sheet name in global results.
tags: [decision, search, dependency]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T23:00:00Z" }
sources:
  - id: design
    resource: /design/matcher.md
    title: Matcher
  - id: quirks
    resource: /legacy/known-quirks.md
    title: Legacy quirks and bugs
---

# Decision

The owner chose on 2026-12-12, after seeing the legacy filter and a proposed design:

1. **Accents are folded**, so `ecrire` finds `écrire`. This adds the module `golang.org/x/text` (package `unicode/norm`) as the first dependency of the project.
2. **No score threshold.** Every text that matches all words is returned. Legacy hid weak matches below a score of 50.
3. **Scattered letters** (`tr` for `tar`) are allowed for sheet names only, as in legacy.
4. **Global search results name their sheet** in the subtitle.

The matcher itself, its rules and its scores are in [matcher](../design/matcher.md).[^design]

# Context

Legacy used a third-party scorer whose exact numbers are not worth copying. Its threshold had a side effect: the substring score falls with the length of the text, so a short word could not find a long entry.[^quirks] This is quirk 12 in the list.

# Consequences

- `go.mod` now has a `require`. Dependabot keeps it current and `govulncheck` covers it. Any further dependency still needs its own decision.
- A search can return many weak matches. They rank last, so this costs scrolling, not accuracy.
- Names of the form `OmniFocus` are no longer matched by their capital letters.
- The temporary prefix filter from [decision 0008](0008-query-handling-increment-a.md) is gone.

[^design]: Matcher
[^quirks]: Legacy quirks and bugs
