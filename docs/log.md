# Docs Update Log

## 2026-12-12
* **Update**: Earned the OpenSSF Best Practices passing badge (project 18076); added it to the README and the home page footer, see [quality and security tooling](design/quality-and-security.md).
* **Update**: Added the hand-written summary to the v0.1.0 release notes ([release process](design/release.md)).
* **Creation**: Added `CONTRIBUTING.md` and the release-notes summary convention to the [release process](design/release.md).
* **Update**: Deployed the [project home page](design/project-site.md) to GitHub Pages and set it as the repository homepage.
* **Update**: Added three Alfred screenshots to the [project home page](design/project-site.md).
* **Creation**: Documented the [project home page](design/project-site.md) and recorded [decision 0013](decisions/0013-static-project-site-on-github-pages.md); added `site/` and the Pages workflow.
* **Update**: v0.1.0 published; added the release tag ruleset and recorded the install check in [release process](design/release.md).
* **Creation**: Recorded [decision 0012](decisions/0012-changelog-from-commit-messages.md): release notes are generated from commit messages.
* **Update**: Recorded the first release run (v0.1.0 draft) and its checks in [release process](design/release.md).
* **Creation**: Documented the [release process](design/release.md) and recorded [decision 0011](decisions/0011-unsigned-release.md); added the release workflow.
* **Update**: Recorded the owner's Alfred 6 check of open-in-editor in [decision 0010](decisions/0010-open-in-editor-with-system-default-app.md).
* **Creation**: Recorded [decision 0010](decisions/0010-open-in-editor-with-system-default-app.md); entries remember their file and Cmd+Enter opens it.
* **Update**: Recorded the owner's Alfred 6 check of keyword search in [matcher](design/matcher.md).
* **Creation**: Documented the [matcher](design/matcher.md) and recorded [decision 0009](decisions/0009-matcher-behaviour.md); keyword search and fuzzy sheet-name matching now work.
* **Update**: Recorded the owner's Alfred 6 check of listing and paste in [query handling](design/query-handling.md).
* **Creation**: Documented [query handling](design/query-handling.md) and recorded [decision 0008](decisions/0008-query-handling-increment-a.md); added the paste action to the workflow.
* **Update**: Recorded the verified folder-only file picker (`filtermode` 1) in [configuration](design/configuration.md).
* **Creation**: Documented [configuration](design/configuration.md) and recorded [decision 0007](decisions/0007-configuration-through-alfred-workflow-variable.md); the placeholder item now reports the sheet count.
* **Creation**: Documented [sheet discovery](design/sheet-discovery.md) and recorded [decision 0006](decisions/0006-sheet-discovery-behaviour.md); marked quirks 2 and 8 as fixed.
* **Creation**: Documented the [sheet parser](design/sheet-parser.md) and recorded [decision 0005](decisions/0005-sheet-parser-behaviour.md); marked quirks 3 and 11 as fixed.
* **Update**: Added CI, CodeQL, OpenSSF Scorecard, license and Go version badges to the README.
* **Update**: Added `.github/CODEOWNERS` (owner of everything) to [quality and security tooling](design/quality-and-security.md).
* **Update**: Recorded the first GitHub workflow results and the Scorecard score (6.6) in [quality and security tooling](design/quality-and-security.md).
* **Update**: Pinned `go.mod` to Go 1.27.5 after the first CI govulncheck run found GO-2026-7038 in `encoding/json` 1.27.4 ([decision 0003](decisions/0003-workflow-wiring-and-packaging.md)).
* **Creation**: Documented [quality and security tooling](design/quality-and-security.md) and recorded [decision 0004](decisions/0004-quality-and-security-tooling.md).
* **Update**: Recorded that the skeleton imports and runs in Alfred 6.
* **Creation**: Documented the [workflow skeleton](design/workflow-skeleton.md) and recorded [workflow wiring and packaging](decisions/0003-workflow-wiring-and-packaging.md).
* **Creation**: Recorded [MIT license](decisions/0002-mit-license.md) and added `LICENSE`. The docs bundle license is MIT too.
* **Initialization**: Created the OKF v0.3 bundle layout for alfred-cheat-next.
* **Creation**: Documented the legacy workflow ([overview](legacy/overview.md), [sheet format](legacy/sheet-format.md), [query grammar](legacy/query-grammar.md), [architecture](legacy/architecture.md), [known quirks](legacy/known-quirks.md)) from the alfred-cheat source and its graphify graph.
* **Creation**: Recorded the first decision, [rewrite in Go](decisions/0001-rewrite-in-go.md).
