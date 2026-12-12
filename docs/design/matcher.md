---
type: Architecture
title: Matcher
description: How internal/match ranks sheet names and entries against what the user types, and how it differs from the legacy fuzzy filter.
tags: [design, search, matching, go]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T23:00:00Z" }
sources:
  - id: legacy-filter
    resource: /legacy/query-grammar.md
    title: Legacy query grammar
  - id: decision
    resource: /decisions/0009-matcher-behaviour.md
    title: "0009: Matcher behaviour"
---

# Scope

`internal/match` is pure. `NewQuery(text)` prepares a phrase, `Query.Score(text, scattered)` scores one text and `Rank(query, items, text, scattered)` returns the matching items, best first. `internal/results` uses it for sheet names and for entries. See [query handling](query-handling.md) for where each query kind goes.

# Rules

The phrase is split at white space into words. Every word must match the text. Case and accents are ignored: both sides are decomposed (NFD), combining marks are dropped and letters are lower-cased. The text's own words are runs of letters and digits.

For each phrase word the best rule counts:

| Rule | Score | Example against `tar xzf a.tgz extract archive` |
| :-- | :-- | :-- |
| the text starts with the word | 100 | `tar` |
| the word equals a text word | 90 | `archive` |
| a text word starts with it | 80 | `extr` |
| the first letters of the text words start with it | 70 | `txa` |
| the word occurs anywhere | 60 | `zf` |
| its letters occur in order with gaps (optional) | 30 | `tze` |

The scores of the phrase words add up. Texts rank by total score, then by shorter text, then by original order. Only the order of the scores matters, not their values.[^decision]

# Where it is used

| Query | Matched against | Scattered letters |
| :-- | :-- | :-- |
| `cheat ta` (not an exact sheet name) | sheet names | allowed |
| `cheat tar xz` | `comment + " " + command` of the entries of `tar` | not allowed |
| `cheat -s xz` | the same text, over every sheet | not allowed |

An exact sheet name (case-sensitive) is tried first and shows the entries. Two words with an unknown sheet still give "Cheat sheet not found.". A search with no match gives "Not found". In global search the subtitle starts with the sheet name, `tar: extract`.

# Differences from the legacy filter

| Case | Legacy | Now |
| :-- | :-- | :-- |
| Weak matches | Hidden below a score of 50. The substring score falls with the text length, so a short word in a long entry could vanish. | No threshold: every text matching all words is returned. |
| Accents | Folded only when the query is plain ASCII | Always folded, both sides |
| Capitals rule (`of` for `OmniFocus`) | Yes | Covered by the initials rule on words, but a camel-case name is a single word, so `of` no longer matches `OmniFocus` by its capitals. |
| "Initials contain" rule | Yes (95) | Dropped. The substring rule still finds the letters if they are adjacent. |
| Result order | Sum of scores, then alphabetical | Sum of scores, then shorter text, then file order |
| Global results | Command and comment only | Subtitle starts with the sheet name |

# Dependency

Accent folding uses `golang.org/x/text/unicode/norm`, the Go team's text module. It is the only dependency. See [decision 0009](../decisions/0009-matcher-behaviour.md).

# Verified in Alfred

The owner checked these in Alfred 6 on 2026-12-12, against a sheet named `test`: a keyword search inside a sheet, a global search with the sheet name in the subtitle, fuzzy matching of a sheet name, and the "Not found" result.

# Tests

Table-driven cases per rule and per ranking tie-break, accents in composed and decomposed form, non-Latin text, typed items, and the integration cases in `internal/results` and `cmd/cheat`. `FuzzScore` checks that scoring never panics and that a text matches itself. `make fuzz` runs it for 30 seconds: 0.8 million inputs on 2026-12-12 without a failure.

[^decision]: "0009: Matcher behaviour"
