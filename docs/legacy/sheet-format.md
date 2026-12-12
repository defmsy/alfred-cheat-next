---
type: Specification
title: Legacy cheat sheet format
description: How the legacy workflow finds sheet files and parses them into comment and command entries.
tags: [legacy, format, parser]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-12T14:59:47Z" }
sources:
  - id: legacy-code
    resource: https://github.com/wayneyaoo/alfred-cheat
    title: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
    author: "human:wayneyaoo"
---

# Discovery

The rewrite's rules are in [sheet discovery](../design/sheet-discovery.md). The rest of this section describes the legacy code.

The user configures one base directory (see [architecture](architecture.md)). The parser walks it with `os.walk(followlinks=True)`.[^legacy-code]

- Every file is a sheet. The file name is the sheet name (the command it documents, e.g. `tar`).
- Files and directories whose name starts with `.` are skipped.
- Directories only organize files. All sheets are flattened by name: `cheat/a/b/tar` is just `tar`.
- Two files with the same name in different directories collide. See [known quirks](known-quirks.md).
- Sheet files are re-read from disk on every query. There is no index or cache.

# Entry grammar

Entries are separated by a blank line (two consecutive `\n`). Inside an entry, the last line is the command and every line before it is comment.

```
# This is a one line comment.
command one goes here.

# This is a second comment for the second command
# Yes we can have multiple line comment.
# But remember only the last line will be considered "command".
command two goes here

#
command three: in rare cases you don't have any comment, keep an empty # above.

# Any failed parsing will be ignored, like this line because it isn't associated with a command

or this line because it's a single line.
```

Parsing steps, in order:

1. Read the whole file, strip leading and trailing whitespace.
2. Split on `\n\n` and strip each chunk.
3. Split each chunk once from the right on `\n`. A chunk with no newline (single line) is dropped silently.
4. Comment: remove every `#` character, replace each newline with `. `, strip.
5. Command: strip.

Result: an ordered list of `{comment, command}` pairs per sheet.

# Notes for the rewrite

- Step 4 removes `#` anywhere in the comment, not only at line start. The rewrite removes only leading `#` ([decision 0005](../decisions/0005-sheet-parser-behaviour.md)).
- Only an exactly empty line separates entries. A line that holds only spaces does not, so two entries separated by such a line merge into one (the last line wins as command). The rewrite treats such a line as blank (decision 0005).
- Encoding is the Python default for `open()`. The Go version should read UTF-8.

[^legacy-code]: alfred-cheat 1.2.2 (archived upstream, commit 0ebb92c)
