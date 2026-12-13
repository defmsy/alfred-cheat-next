# Design

* [Project home page](project-site.md) - The static GitHub Pages site: content, tests, deployment.
* [Release process](release.md) - From a version tag to a draft release with checksums, SBOM and attestations.
* [Matcher](matcher.md) - How sheet names and entries are ranked against what the user types.
* [Query handling](query-handling.md) - How typed text becomes Alfred items, and what works before the matcher.
* [Configuration](configuration.md) - How the sheet directory is set in Alfred and read by the binary.
* [Sheet discovery](sheet-discovery.md) - How internal/library finds sheet files and combines same-name ones.
* [Sheet parser](sheet-parser.md) - How internal/sheet turns sheet text into entries and where it differs from legacy.
* [Quality and security tooling](quality-and-security.md) - Free CI, lint, vulnerability and supply-chain tools and their rules.
* [Workflow skeleton](workflow-skeleton.md) - Repository layout, Alfred wiring and build of the first Go increment.
