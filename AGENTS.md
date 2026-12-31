# AGENTS.md

This file provides guidance to coding agents when working with code in this repository.

## Writing style

- Avoid text in parentheses: it reads poorly.

## Architecture

`README.md` lists the commands.

- `main.go` serves the embedded `web/index.html`. The file is committed so that `go run ...@latest` works.
- `cmd/build` renders `web/index.html` from `page.tmpl` and a local chat dump. Run it after any template change.
- `internal/markdown` renders the 2025 report for `cmd/build`. It supports only the Markdown that the report uses.

Use only the standard library and `golang.org/x` packages.

The repository is public. Commit aggregates only: no raw messages, user records or Telegram sessions.
Per-person totals with the name and username are aggregates. Do not add IDs or full last names.

Do not edit `docs/2025_yearinreview_GolangUA.md`. It is an old artifact, and its issues are accepted:
raw messages, user IDs, full last names, dead links and wrong plural forms.

## GitHub Pages

`.github/workflows/pages.yml` publishes <https://alexandear.github.io/golangua-2026-wrapped/>.

- A push to `main` deploys when it changes `web/index.html`, `web/og.png` or the workflow itself. The workflow can also be run manually.
- A change to `page.tmpl` or `cmd/build` reaches the site only after you rebuild and commit `web/index.html`.
- Only `web/index.html` and the link preview `web/og.png` are published. The preview is a hand-made image: update it when its numbers change.
- Inline any new asset, or add it to the `_site` copy step and the `paths` filter.
- Pin actions to commit hashes and keep the version in a trailing comment.

## Git

Commit directly to `main`. Do not create a branch unless asked.
