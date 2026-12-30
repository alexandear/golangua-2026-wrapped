# AGENTS.md

This file provides guidance to coding agents when working with code in this repository.

## Writing style

- Avoid text in parentheses: it reads poorly.

## Architecture

`README.md` lists the commands.

- `main.go` serves the embedded `index.html`. The file is committed so that `go run ...@latest` works.
- `cmd/build` renders `index.html` from `page.tmpl` and a local chat dump. Run it after any template change.
- `cmd/report` is an independent Markdown report over the same dump.

The repository is public. Commit aggregates only: no raw messages, user records or Telegram sessions.

## GitHub Pages

`.github/workflows/pages.yml` publishes <https://alexandear.github.io/golangua-2026-wrapped/>.

- A push to `main` deploys when it changes `index.html` or the workflow itself. The workflow can also be run manually.
- A change to `page.tmpl` or `cmd/build` reaches the site only after you rebuild and commit `index.html`.
- Only `index.html` is published. Inline any new asset, or add it to the `_site` copy step and the `paths` filter.
- Pin actions to commit hashes and keep the version in a trailing comment.

## Git

Commit directly to `main`. Do not create a branch unless asked.
