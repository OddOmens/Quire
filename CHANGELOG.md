# Changelog

All notable changes to Quire. Versions follow [semantic versioning](https://semver.org); each release's section here becomes its GitHub release notes.

## [Unreleased]

### Changed

- Backups take a database snapshot only when the database changed since the last one, and write it once instead of twice. An hourly backup of an idle Quire no longer rewrites the whole database every hour.
- `QUIRE_SNAPSHOT_DIR` puts that temporary snapshot on another disk.

## [0.1.1] - 2026-12-04

### Security

- **Updated `ws`** (used only by the frontend's build and test tools) for GHSA-37g9-w4hg-h9qr, a memory-exhaustion denial of service.
- **Updated React Router** to 8.5.3, past the React Router advisories GHSA-2rq8-3rm6-2w8f and GHSA-qhgm-jj2j-75wj. Quire uses React Router only in the browser, without server rendering, so it was not exposed to the server-side one.

### Changed

- **Dependencies:** Go modules `golang.org/x/crypto` 0.59.0, `golang.org/x/net` 0.62.0 and `modernc.org/sqlite` 1.63.0; the editor (Tiptap 3.35, CodeMirror), Mermaid 12.4, DOMPurify 3.5, Vite 8.4 and other minor frontend updates; GitHub Actions `setup-go` 7.1.0 and `login-action` 4.8.0.

### Docs

- **A new README:** screenshots, a feature overview, the Odd Omens app family, and a security summary that says plainly what is and isn't encrypted, including the post-quantum HTTPS you get behind Tailscale Serve.

## [0.1.0] - 2026-11-25

First public release.

### Added

- **Spaces and nested pages**, each page a plain Markdown file on your server, edited with a visual block editor (`/` for blocks, tables, math, Mermaid, media, embeds and more).
- **Links and backlinks** with `[[`, rewritten for you on renames and moves.
- **Databases, formulas and forms**: typed columns; table, board, calendar, gallery and chart views; spreadsheet-style formulas; forms with public links. Rows are a `.csv` beside the page.
- **Search** across titles and full text that lists the sections that fit best and copes with other word forms and misspellings, plus tags, a link graph, open tasks and missing links per space.
- **Ask**: type a question in plain words and get the section of your pages that answers it. It is search, not AI: nothing leaves the server.
- **History and trash**, including changes made to the files outside Quire.
- **Backups to [Coffer](https://github.com/OddOmens/Coffer)** on a schedule, and import from Markdown folders, Obsidian, Notion and Docmost.
- **Sharing** a page read-only by link, **live sync** between open tabs and devices, and an installable app for phones.
- **Sign-in** with a password and optional two-factor codes; secret warnings for pages that look like they hold a password or key.
- Images for x86-64 and ARM64 on GitHub Container Registry: `ghcr.io/oddomens/quire`.

[Unreleased]: https://github.com/OddOmens/Quire/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/OddOmens/Quire/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/OddOmens/Quire/releases/tag/v0.1.0
