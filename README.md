# GolangUA 2026 Wrapped

The 2026 year in review of the Ukrainian Go community chat [GolangUA](https://t.me/golang_ua_official).

Read it online at <https://alexandear.github.io/golangua-2026-wrapped/>.

## Run

```sh
go run github.com/alexandear/golangua-2026-wrapped@latest
```

Then open <http://localhost:8080>. Use `-addr` to listen elsewhere.

## Rebuild the page

Chat history is not stored here. Dump it with [tg_history_dumper](https://github.com/alexandear-org/tg_history_dumper/tree/golangua-year-in-review-2026), then point the builder at the directory that holds the `1204859208_GolangUA` dump, `year_in_review_2026.json` and `golangua_senders.csv`:

```sh
go run ./cmd/build -history ../tg_history_dumper/history_2026
```

This overwrites `index.html`. Edit `cmd/build/page.tmpl`, not the output. A push to `main` publishes the new page to GitHub Pages.

The builder does not create `year_in_review_2026.json`. Some numbers and titles are typed into the template and into `cmd/build/main.go`.

## Year in review 2025

The committed `reports/2025_yearinreview_GolangUA.md` was generated with the [`golangua-year-in-review-2025` branch of tg_history_dumper](https://github.com/alexandear-org/tg_history_dumper/tree/golangua-year-in-review-2025).
