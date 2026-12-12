---
type: Architecture
title: Sheet parser
description: How internal/sheet turns the text of one cheat sheet into entries, and where it differs from the legacy parser.
tags: [design, parser, go]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T17:30:00Z" }
sources:
  - id: legacy-format
    resource: /legacy/sheet-format.md
    title: Legacy cheat sheet format
---

# Scope

`internal/sheet` is pure: `Parse(text string) []Entry` takes the content of one sheet and returns its entries. It reads no files and cannot fail. Finding sheets on disk is the next increment. See [sheet format](../legacy/sheet-format.md) for the legacy rules.[^legacy-format]

# Rules

0. A leading UTF-8 byte order mark is removed.
1. Line endings `\r\n` and `\r` become `\n`. The legacy Python code got this from text-mode file reading.
2. A line that is empty or holds only white space is blank. Blank lines separate blocks of consecutive non-blank lines.
3. A block of one line is not an entry and is ignored. This is documented legacy behaviour.
4. In a block of two or more lines, the last line (trimmed) is the command and the lines above it are the comment.
5. Each comment line loses its surrounding white space and its leading `#` characters. A `#` inside the line stays.
6. Comment lines that end up empty (a bare `#`) are dropped. The rest are joined into one line with `. `, or with a space when the previous line already ends in `.`, `!` or `?`.

# Differences from the legacy parser

| Case | Legacy | Now | Why |
| :-- | :-- | :-- | :-- |
| `# use C# here` | `use C here` | `use C# here` | Legacy deleted every `#`. See [decision 0005](../decisions/0005-sheet-parser-behaviour.md). |
| Line holding only spaces between two entries | Entries merge, the last line wins as command | Line separates entries | Invisible white space must not change the result. Decision 0005. |
| Comment lines `# a.` and `# b` | `a.. b` | `a. b` | Avoids a doubled period. Small tidy-up, not a decision: the comment is only displayed and searched. |
| Bare `#` line above other comment lines | Leaves a stray `. ` | Dropped | Same reason. |

Everything else matches the legacy rules, including the demo sheet from the legacy README (`testdata/demosheet`).

# Structure

`Parse` composes five small functions: `normalizeNewlines`, `splitBlocks`, `parseBlock`, `joinComment` (using `stripCommentMarker` and `separatorAfter`). Each does one thing and is covered through `Parse` by table-driven tests.

# Tests

- Table-driven cases for each rule and each difference above, the legacy demo sheet, CRLF and CR input, and non-ASCII text.
- `FuzzParse` asserts for any input: no panic, no empty command, a trimmed command, no newline inside an entry, valid UTF-8 out for valid UTF-8 in. `make fuzz` runs it for 30 seconds. A 30-second run on 2026-12-12 executed 3.5 million inputs without a failure. Plain `go test` runs only the seeds.
- Statement coverage of the package is 100%.

[^legacy-format]: Legacy cheat sheet format
