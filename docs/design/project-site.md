---
type: Architecture
title: Project home page
description: The static home page published with GitHub Pages, what it contains, how it is tested and how it is deployed.
tags: [design, website, github-pages]
status: draft
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T05:00:00Z" }
sources:
  - id: bp-criteria
    resource: https://www.bestpractices.dev/en/criteria/0
    title: OpenSSF Best Practices passing criteria
---

# What it is

A single page at `https://defmsy.github.io/alfred-cheat-next/` that says what the project does and how to install it. It is the "project website" that the OpenSSF Best Practices form asks for.[^bp-criteria] GitHub Pages is free for public repositories and the page has no running cost.

# Content

Hero with a download button, then three numbered steps (write a sheet, type `cheat`, install), a short "about" with credit to the original alfred-cheat, and a footer with the source, releases, bug reports, security policy and license. It makes no claim that the software does not do, shows no invented numbers and links to the latest release instead of naming a version, so it does not go stale at each release.

The install commands are the README's. A test checks that both files contain the same commands.

# Build

Hand-written HTML and CSS in `site/`. There is no build step, no JavaScript, no web font and no third-party request. Colours are CSS variables with a light and a dark scheme that follow the system. Headings use the system serif, text the system sans and code the system monospace. The owner chose this over a Vite template build and over publishing the docs with a site generator.

# Screenshots

Three real Alfred 6 screenshots, taken by the owner on 2026-12-12 with the dark default theme, from a throw-away folder of sample sheets (`tar`, `unzip`, `git`, `docker`, `find`; 15 entries) that is not part of the repository:

| File | Query | Placement |
| :-- | :-- | :-- |
| `assets/alfred-search-all.png` | `cheat -s extract` | Under the hero |
| `assets/alfred-sheets.png` | `cheat` | Section 2, first |
| `assets/alfred-sheet.png` | `cheat tar` | Section 2, second |

The captures included a margin with parts of the desktop behind the window, so each was cropped to the window frame and given transparent rounded corners. They are 1440 px wide and shown at 720 px, so they stay sharp on high-density screens. Each is 215 to 325 KB. The CSS adds no border: the images have their own rounded corners.

To replace one, take a new capture, crop it the same way, keep the file name, and keep `width` and `height` at half the file's size. The tests fail if the proportions, the alt text or the size are wrong.

# Tests (`site/site_test.go`)

- One `h1` and one `main`, a title, a description of at least 40 characters, a canonical link and `lang="en"`.
- The skip link is the first link, ids are unique and every `#anchor` and local file exists.
- Exactly three images. Each has alt text of at least 60 characters, a `width` and `height` that match the PNG's proportions, a file at least twice as wide as the displayed width, and a size of at most 400 KB.
- Only expected external addresses: this repository, the original alfred-cheat and the page's own URL.
- `404.html` is `noindex` and has one `h1`.
- Every text and background colour pair that the CSS combines reaches WCAG AA (4.5:1) in the light and the dark scheme.
- The install commands match the README.

Mutation checks: lowering the contrast of one colour, adding an external link, a dead anchor, an `<img>` without `alt`, a wrong `height` and a too-short alt text each fail the matching test.

# Deployment

`.github/workflows/pages.yml` runs on pushes to `main` that touch `site/` and on demand. It runs the site tests, copies `site/` without the Go test into `_site/`, and publishes it with GitHub's official Pages actions, pinned by SHA. The job has `pages: write` and `id-token: write`, only for itself. Pages is set to deploy from GitHub Actions, not from a branch.

# Checked and not checked

Local preview: `python3 -m http.server --directory site 8000`, then open `http://localhost:8000/`. The 404 page uses absolute paths under `/alfred-cheat-next/`, so it only looks right once deployed.

Checked in a browser on 2026-12-12 at 1280 and 390 pixels wide, in the light and the dark scheme, with the screenshots: no overflow, readable code blocks and table, the screenshots sit in the text column and read well on both backgrounds. Not checked: Lighthouse scores, other browsers.

# Deployed (2026-12-12)

Pages was enabled with the source "GitHub Actions", and the repository homepage was set to `https://defmsy.github.io/alfred-cheat-next/`. The first run of `pages.yml` passed. Checked on the live site: the home page, the style sheet, the three screenshots and `404.html` answer 200 with the right content types. An unknown path and `site_test.go` answer 404 with the styled not-found page, so the Go test file is not published. In a browser the images load at 720 px and the links point only to this repository and the original alfred-cheat. GitHub serves the pages with `cache-control: max-age=600`, so a change can take up to ten minutes to show.

[^bp-criteria]: OpenSSF Best Practices passing criteria
