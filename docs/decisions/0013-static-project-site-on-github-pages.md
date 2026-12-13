---
type: Decision Record
title: "0013: Static project site on GitHub Pages"
description: A hand-written, English-only, dependency-free page deployed by GitHub Actions to GitHub Pages.
tags: [decision, website, github-pages]
status: stable
generated: { by: "hermes-agent/claude-sonnet-5-5", at: "2026-12-13T05:00:00Z" }
sources:
  - id: design
    resource: /design/project-site.md
    title: Project home page
---

# Decision

The owner chose on 2026-12-12:

- **Hand-written HTML and CSS**, without a build step, over a Vite template build and over a site generator for the docs.
- **English only.** The README, the docs and the Alfred audience are English.
- **Screenshots from the owner.** The page was built first, then the owner took three Alfred screenshots of a sample folder, and they were cropped and added.
- **GitHub Pages** at the free `github.io` address, deployed from a workflow, with the repository's homepage field pointing to it.

Details are in [project home page](../design/project-site.md).[^design]

# Consequences

- One more workflow with `pages: write` permission, and a Pages setting that must stay on "GitHub Actions".
- The page is not part of the release. It changes with `main`, so it must never name a version.
- A French version, a custom domain and the docs bundle on the site are possible later increments.
- Every change to `site/` runs the site tests before it is published.

[^design]: Project home page
