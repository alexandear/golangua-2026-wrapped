# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Writing style

- Уникай використання тексту в дужках: такий текст погано читається.

## Architecture

`README.md` lists the commands.

- `main.go` serves the embedded `index.html`. The file is committed so that `go run ...@latest` works.
- `cmd/build` renders `index.html` from `page.tmpl` and a local chat dump. Run it after any template change.
- `cmd/report` is an independent Markdown report over the same dump.

The repository is public. Commit aggregates only: no raw messages, user records or Telegram sessions.

## Git

Commit directly to `main`. Do not create a branch unless asked.
