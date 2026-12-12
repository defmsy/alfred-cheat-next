# AGENTS.md

Guidance for AI coding agents and contributors working on alfred-cheat-next. `CLAUDE.md` is a symlink to this file: edit `AGENTS.md` only.

## What this project is

A Go rewrite of the archived Python Alfred workflow [alfred-cheat](https://github.com/wayneyaoo/alfred-cheat). It searches the user's own plain-text cheat sheets from Alfred. See [`README.md`](README.md) for the user-facing summary.

**Current state: pre-code.** No `go.mod` and no source yet. The next step is the first Go increment (see "Next steps").

## Read the docs first

The design lives in `docs/`, an [OKF v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) bundle. Before changing behaviour, read:

1. `docs/index.md`: map of the bundle.
2. `docs/legacy/sheet-format.md` and `docs/legacy/query-grammar.md`: the behaviour to preserve.
3. `docs/legacy/known-quirks.md`: legacy bugs to fix on purpose, not by accident.
4. `docs/decisions/`: choices already made. Do not reopen them without asking.

The legacy source is not in this repo. A local clone is at `~/Projects/open-source/alfred-cheat`, with a graphify graph in its `graphify-out/` (`GRAPH_REPORT.md`, `graph.json`). The vendored `workflow/` directory there is the third-party Alfred-Workflow library and is excluded from the graph.

## Conventions

- **Language:** Go (Go 1.27 is installed locally). Standard library first; add a dependency only when it earns its place, and record it in a decision record.
- **Increments:** small, one reviewable step at a time. Show a design for approval before building anything non-trivial. Settle small choices yourself and state them in one line.
- **Tests:** write tests with the code. Run `go vet ./...` and `go test ./...` before reporting a step done once a `go.mod` exists.
- **Commits:** one concern per commit. Do not push, tag or open PRs unless asked.
- **No secrets** in the repo. Sheet content is user data: never log it beyond what a test needs.

## Keeping the docs current

The docs are part of the deliverable, not an afterthought.

- Behaviour change, new component or new decision: add or update the matching concept in `docs/` in the same change.
- Add an entry to `docs/log.md` (newest date first, `## YYYY-MM-DD`) for every docs change.
- Update the `index.md` of the directory when you add or remove a concept.
- Concept files need frontmatter with at least `type`. Agent-written content records `generated: { by: "<producer>/<version>", at: "<RFC 3339 instant>" }`. Never write a `verified` entry with a `human:` actor: only the owner confirms content.
- Validate before finishing a docs change. The checker is OKF's `skills/okf-generate/scripts/validate.py`:
  `python3 validate.py docs --strict` (needs PyYAML; fetch the script from the OKF repo, it is not vendored here). Last run: 11 files, 0 errors, 0 warnings.

## Next steps

1. Initialize the Go module and a minimal `cheat` binary that parses a sheet (port the parsing rules in `docs/legacy/sheet-format.md`, with table-driven tests built from the legacy README example).
2. Query dispatcher for the grammar in `docs/legacy/query-grammar.md`.
3. Alfred Script Filter JSON output, then workflow packaging.

Order and scope are the owner's call: ask before starting step 2 or later.
