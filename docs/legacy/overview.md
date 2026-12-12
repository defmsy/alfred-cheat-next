---
type: Legacy Project
title: alfred-cheat (legacy) overview
description: What the archived Python alfred-cheat workflow is, who made it and how big it is.
resource: https://github.com/wayneyaoo/alfred-cheat
tags: [legacy, overview]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-code
    resource: https://github.com/wayneyaoo/alfred-cheat
    title: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
    author: "human:wayneyaoo"
---

# What it is

alfred-cheat is an Alfred workflow by Wayne Yao (MIT, 2019). The user keeps cheat sheets as plain text files in a directory. The workflow lets them list, fuzzy-search and paste entries from Alfred.[^legacy-code]

It was inspired by [cheat](https://github.com/cheat/cheat) and differs from [tldr](https://github.com/tldr-pages/tldr) in that the user owns the content.

# Status

Archived by its author: no further development, no known active fork. Last version `1.2.2` (workflow `info.plist` says `1.2.1`). Python 3 is required from 1.2.1 on, with the vendored Alfred-Workflow library.

# Size and shape

- Own code: about 250 lines in 6 Python files (`cheat.py`, `config.py`, `lib/config.py`, `lib/options.py`, `lib/parser.py`, `lib/__init__.py`).
- Vendored third-party code: about 6,000 lines in `workflow/` ([Alfred-Workflow](https://github.com/deanishe/alfred-workflow) with a py3 port). This is the only dependency, shipped inside the repo.
- Code graph (graphify, AST only, vendored library excluded): 29 nodes, 42 edges. Core abstractions by connectivity: `Parser` (11 edges), `Options` (10), `Config` (6). See [architecture](architecture.md).

# What the rewrite must keep

- The [sheet format](sheet-format.md): existing sheets must keep working.
- The [query grammar](query-grammar.md): same keywords and behaviours.
- Two Alfred entry points: the `cheat` search keyword and the `cf` configuration keyword.

# Out of scope in the original

Editing sheets inside Alfred. The author rejected it on purpose: use an editor. The only editor hook is the `cmd` modifier that opens the sheet file.

[^legacy-code]: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
