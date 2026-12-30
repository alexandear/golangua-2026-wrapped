# golangua-2026-wrapped

The 2026 year in review of the Ukrainian Go community chat [GolangUA](https://t.me/golang_ua_official).

## Run

The repository is private, so Go must fetch it directly from GitHub. Tell Git once to use SSH for it:

```sh
git config --global url."git@github.com:alexandear/golangua-2026-wrapped".insteadOf https://github.com/alexandear/golangua-2026-wrapped
```

Then run:

```sh
GOPRIVATE=github.com/alexandear/golangua-2026-wrapped go run github.com/alexandear/golangua-2026-wrapped@latest
```

Then open <http://localhost:8080>. Use `-addr` to listen elsewhere.

## Rebuild the page

Chat history is not stored here. Dump it with [tg_history_dumper](https://github.com/3bl3gamer/tg_history_dumper), then point the builder at the directory that holds the `1204859208_GolangUA` dump, `year_in_review_2026.json` and `golangua_senders.csv`:

```sh
go run ./cmd/build -history ../tg_history_dumper/history_2026
```

This overwrites `index.html`. Edit `cmd/build/page.tmpl`, not the output.

The builder does not create `year_in_review_2026.json`. Some numbers and titles are typed into the template and into `cmd/build/main.go`.

## Markdown report

```sh
go run ./cmd/report -history ../tg_history_dumper/history -year 2026 -chat-id 1204859208 > review.md
```
