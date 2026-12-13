# alfred-cheat-next

[![CI](https://github.com/defmsy/alfred-cheat-next/actions/workflows/ci.yml/badge.svg)](https://github.com/defmsy/alfred-cheat-next/actions/workflows/ci.yml)
[![CodeQL](https://github.com/defmsy/alfred-cheat-next/actions/workflows/codeql.yml/badge.svg)](https://github.com/defmsy/alfred-cheat-next/actions/workflows/codeql.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/defmsy/alfred-cheat-next/badge)](https://scorecard.dev/viewer/?uri=github.com/defmsy/alfred-cheat-next)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18076/badge)](https://www.bestpractices.dev/projects/18076)
[![License: MIT](https://img.shields.io/github/license/defmsy/alfred-cheat-next)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/defmsy/alfred-cheat-next)](go.mod)

A Go rewrite of [alfred-cheat](https://github.com/wayneyaoo/alfred-cheat), the Alfred workflow that makes your own plain-text cheat sheets searchable from Alfred.

The original is archived and unmaintained (its author moved to Linux). This project keeps its idea and its sheet format, and rebuilds the engine in Go.

> **Status: usable. Latest release: [v0.1.0](https://github.com/defmsy/alfred-cheat-next/releases/tag/v0.1.0).** `cheat` lists your sheets, lists and searches the entries of a sheet, searches all sheets and pastes the entry you pick. Cmd+Enter opens the sheet file in your default app. Only Alfred 6 is tested, and the release is not signed (see Install).

## What it will do

Same behaviour as the original, once finished, as a single Go binary with no Python runtime:

- Point it at a directory of cheat sheets (plain text files named after the command, e.g. `tar`, `nmap`).
- Type `cheat` in Alfred to list sheets, `cheat <sheet>` to list its entries, `cheat <sheet> <keyword>` to search one sheet, `cheat -s <keyword>` to search all of them.
- Press Enter to paste an entry, or Cmd+Enter to open its sheet file in your default app.

The original sheet format (a comment block, then the command, entries separated by a blank line) stays valid, so existing sheets keep working.

## Install

Download the latest release from the [Releases page](https://github.com/defmsy/alfred-cheat-next/releases): `alfred-cheat-next-X.Y.Z.alfredworkflow`, `checksums.txt` and `sbom.spdx.json`. Needs Alfred 6 (the only version tested).

```sh
# in the folder you downloaded to
shasum -a 256 -c checksums.txt
gh attestation verify alfred-cheat-next-X.Y.Z.alfredworkflow --repo defmsy/alfred-cheat-next
```

The workflow is **not signed or notarized**. macOS blocks the binary of a downloaded, unsigned workflow, and Alfred then shows no results. After you have checked the file as above, clear the download flag **before** you import it:

```sh
xattr -d com.apple.quarantine alfred-cheat-next-X.Y.Z.alfredworkflow
```

Then double-click the file to import it, choose your cheat sheet folder, and disable the legacy alfred-cheat workflow if you have it (both use the keyword `cheat`).

## Build

Needs Go 1.27.5 or later and macOS.

```sh
make all       # go vet, go test -race, native build in bin/
make lint      # golangci-lint (also: make vuln, make actionlint)
make package   # dist/alfred-cheat-next.alfredworkflow (universal binary)
```

Double-click the `.alfredworkflow` file to import it into Alfred. Alfred asks for your cheat sheet folder (change it later with **Configure Workflow…** on the workflow). Then type `cheat`. Disable the legacy alfred-cheat workflow first: both use the keyword `cheat`.

## Documentation

Project home page: <https://defmsy.github.io/alfred-cheat-next/>.

Internal docs live in [`docs/`](docs/index.md) as an [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF v0.3) bundle: Markdown files with YAML frontmatter. Start at [`docs/index.md`](docs/index.md). It holds the analysis of the legacy workflow and the decision records for the rewrite.

## Working on it

Agents and contributors: read [`AGENTS.md`](AGENTS.md) first (`CLAUDE.md` is a symlink to it).

## Contributing

Bug reports, ideas and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Security

Report vulnerabilities privately, see [SECURITY.md](SECURITY.md).

## Credits and license

Inspired by the behaviour of [alfred-cheat](https://github.com/wayneyaoo/alfred-cheat) by Wayne Yao (MIT). The legacy code is not copied into this repository.

Licensed under the [MIT License](LICENSE), copyright (c) 2026 Jean-Luc Mounsamy.
