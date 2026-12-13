# Contributing to alfred-cheat-next

Thanks for your interest. This is a small project with one maintainer, so the process is short.

## Report a bug or ask for a feature

Open an issue on [GitHub](https://github.com/defmsy/alfred-cheat-next/issues). For a bug, please say:

- what you typed in Alfred and what you expected to see,
- what you saw instead, with a screenshot if it helps,
- your macOS and Alfred versions and the workflow version (shown in Alfred Preferences, or in the release you installed),
- a small sample sheet that shows the problem, if it is about parsing or search.

The maintainer aims to reply within a week. A reply is an acknowledgement, not a promise to fix.

**Security problems are different.** Do not open a public issue. Follow [SECURITY.md](SECURITY.md).

## Propose a change

1. **Open an issue first** for anything bigger than a typo or a small fix, so you do not build something that does not fit. Behaviour that comes from the original alfred-cheat is documented in [`docs/legacy/`](docs/legacy/index.md), and the choices made since are in [`docs/decisions/`](docs/decisions/index.md). Reopening one of those decisions needs a discussion first.
2. Fork the repository, make your change on a branch and open a **pull request** against `main`. Keep it to one concern.
3. The maintainer reviews it. CI must pass: tests, lint, vulnerability check, CodeQL and, for workflow changes, a workflow lint.

The maintainer works directly on `main` and tags releases; outside contributions come through pull requests.

## What a change must have

You need Go (the version in `go.mod`) and macOS to build the package. Run these before you open the pull request:

```sh
make all        # go vet, go test -race, build
make lint       # golangci-lint, pinned to the version CI uses
make vuln       # govulncheck, when dependencies changed
make fuzz       # 30 seconds per fuzz target, when you changed a parser or the matcher
make actionlint # after editing a GitHub workflow
```

- **Tests come with the code.** New behaviour needs a test that fails without the change, and a bug fix needs a test that reproduces the bug. Tests are table-driven and named for the behaviour they pin. Anything that parses text typed or stored by a user also gets a fuzz test.
- **Coding standard.** `gofmt` formatting and the linters in `.golangci.yml` are required, with no warnings left. Beyond that the project follows clean code principles: names that say what a thing is, short single-purpose functions, comments that explain why, narrow packages, pure logic apart from I/O, and no speculative code. The longer list is under "Clean code" in [AGENTS.md](AGENTS.md).
- **Dependencies.** The standard library comes first. A new dependency needs a reason and a decision record in `docs/decisions/`.
- **Documentation.** A change in behaviour updates the matching file in `docs/` and adds a line to `docs/log.md`. The docs are an [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) bundle; check it with the validator described in `AGENTS.md`.
- **Commit messages** use [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `ci:`, `chore:`, `refactor:`, `test:`, `perf:` or `build:`, with `!` before the colon for a breaking change. The subjects become the release notes, so write them for a reader of the release page.
- **No secrets** in the code, tests or sample sheets.

## License

By contributing you agree that your work is released under the [MIT License](LICENSE).

## Conduct

Be respectful and keep to the point. The maintainer may close discussions that are not.
