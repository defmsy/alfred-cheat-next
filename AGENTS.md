# AGENTS.md

Guidance for AI coding agents and contributors working on alfred-cheat-next. `CLAUDE.md` is a symlink to this file: edit `AGENTS.md` only.

## What this project is

A Go rewrite of the archived Python Alfred workflow [alfred-cheat](https://github.com/wayneyaoo/alfred-cheat). It searches the user's own plain-text cheat sheets from Alfred. See [`README.md`](README.md) for the user-facing summary.

**Current state:** the workflow builds and runs, and `cheat` returns one placeholder item. The sheet directory is configured through Alfred (`internal/config`). `cheat` lists sheets, lists and searches a sheet's entries, searches all sheets (`internal/match` ranks them) pastes a chosen command and opens its sheet file with Cmd+Enter. Layout: `cmd/cheat` (entry point), `internal/alfred` (Script Filter JSON), `internal/sheet` (parses one sheet's text), `internal/library` (finds and merges sheet files), `internal/config` (reads the settings from the environment), `internal/query` (parses the typed text), `internal/match` (ranks texts against a phrase), `internal/results` (builds Alfred items), `internal/changelog` and `cmd/changelog` (release notes from commit subjects), `site/` (the GitHub Pages home page, plain HTML and CSS with its tests), `workflow/info.plist`, `Makefile`. See `docs/design/` (workflow skeleton, configuration, query handling, matcher, sheet parser, sheet discovery, release process, project home page).

## Read the docs first

The design lives in `docs/`, an [OKF v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) bundle. Before changing behaviour, read:

1. `docs/index.md`: map of the bundle.
2. `docs/legacy/sheet-format.md` and `docs/legacy/query-grammar.md`: the behaviour to preserve.
3. `docs/legacy/known-quirks.md`: legacy bugs to fix on purpose, not by accident.
4. `docs/decisions/`: choices already made. Do not reopen them without asking.

The legacy source is not in this repo. A local clone is at `~/Projects/open-source/alfred-cheat`, with a graphify graph in its `graphify-out/` (`GRAPH_REPORT.md`, `graph.json`). The vendored `workflow/` directory there is the third-party Alfred-Workflow library and is excluded from the graph.

## Conventions

- **Language:** Go (`go.mod` pins 1.27.5, which is installed locally; raise the pin when govulncheck reports a standard-library fix). Standard library first; add a dependency only when it earns its place, and record it in a decision record. The only dependency so far is `golang.org/x/text` (accent folding, ADR 0009).
- **Clean code:** the owner asked for clean code principles on this project. In practice:
  - Names say what a thing is or does (`splitBlocks`, `stripCommentMarker`); no abbreviations, no `util` or `helper` packages.
  - Functions are short, do one thing and stay at one level of abstraction. Extract a function instead of writing a comment that explains a block.
  - Comments explain why or state a contract (what is returned, what is ignored). Every exported identifier has a doc comment. No commented-out code.
  - Packages are small and narrow: `internal/<noun>` with a few exported names. Pure logic (parse, match) is separate from I/O (files, stdout), so it tests without a disk.
  - Handle or return every error; no panics for bad input. Prefer returning values over mutating shared state.
  - No speculative code: no unused parameters, interfaces with one implementation, options or layers that nothing needs yet (YAGNI). Duplicate once, abstract on the third use.
  - Tests are table-driven, named for the behaviour they pin, and the first documentation of the rules. Add a fuzz test for every parser of untrusted text.
- **Contributions and releases:** `CONTRIBUTING.md` is the public version of these conventions. Keep the two in step. Before a release is published, draft the hand-written summary for its notes (`docs/design/release.md`, "Release notes"); the owner edits and publishes.
- **Increments:** small, one reviewable step at a time. Show a design for approval before building anything non-trivial. Settle small choices yourself and state them in one line.
- **Tests:** write tests with the code. Run `make all` (`go vet`, `go test -race`, build) and `make lint` before reporting a step done, `make vuln` when dependencies change, `make fuzz` after touching a parser, `make package` when the workflow or plist changes, and `make actionlint` after editing a GitHub workflow. Never push a release tag unless the owner asks.
- **CI and security:** see `docs/design/quality-and-security.md`. Pin every GitHub Action by commit SHA, keep top-level workflow `permissions` at `contents: read`, and keep tool versions in the `Makefile` and `ci.yml` identical.
- **Commits:** one concern per commit, subject in Conventional Commits form (`feat:`, `fix:`, `docs:`, `ci:`, `chore:`, `refactor:`, `test:`, `perf:`, `build:`; `!` for a breaking change). The subjects become the release notes (`cmd/changelog`, ADR 0012), so write them for a reader of the release page. Do not push, tag or open PRs unless asked.
- **No secrets** in the repo. Sheet content is user data: never log it beyond what a test needs.

## Keeping the docs current

The docs are part of the deliverable, not an afterthought.

- Behaviour change, new component or new decision: add or update the matching concept in `docs/` in the same change.
- Add an entry to `docs/log.md` (newest date first, `## YYYY-MM-DD`) for every docs change.
- Update the `index.md` of the directory when you add or remove a concept.
- Concept files need frontmatter with at least `type`. Agent-written content records `generated: { by: "<producer>/<version>", at: "<RFC 3339 instant>" }`. Never write a `verified` entry with a `human:` actor: only the owner confirms content.
- Validate before finishing a docs change. The checker is OKF's `skills/okf-generate/scripts/validate.py`:
  `python3 validate.py docs --strict` (needs PyYAML; fetch the script from the OKF repo, it is not vendored here). Last run: 32 files, 0 errors, 0 warnings.

## Next steps

No increment is planned. v0.1.0 is released (see `docs/design/release.md`). Candidates, none started: a configurable editor field (ADR 0010), a per-file warning instead of failing on one unreadable sheet (`docs/design/sheet-discovery.md`), Developer ID signing and notarization (ADR 0011), and testing other Alfred versions. The OpenSSF Best Practices passing badge is earned (project 18076); keep its answers true (`docs/design/quality-and-security.md`).

Order and scope are the owner's call: ask before starting any of them.
