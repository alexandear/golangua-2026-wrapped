# golangua-2026-wrapped

The 2026 year in review of the Ukrainian Go community chat [GolangUA](https://t.me/golang_ua_official).
Read it online at <https://alexandear.github.io/golangua-2026-wrapped/>.

<a href="screenshots/1-overview.png"><img src="screenshots/1-overview.png" width="400" alt="Overview"></a>
<a href="screenshots/2-activity.png"><img src="screenshots/2-activity.png" width="400" alt="Activity heatmap"></a>

To run the published version and open it in the browser:

	go run github.com/alexandear/golangua-2026-wrapped@latest -open

## Local Development

For local development, simply build and run. It serves on localhost:8080.
Use `-http` to listen elsewhere, `-open` to open the browser and `-help` to list the flags.

	go run .

To rebuild the page and reload the browser when a `.go` or `.tmpl` file changes,
use [Air](https://github.com/air-verse/air), then open <http://localhost:8080>:

	go install github.com/air-verse/air@latest
	air

Air needs the chat dump described below. `.air.toml` reads it from
`../../alexandear-org/tg_history_dumper/history_2026`. Change the path there if your dump is elsewhere.

## Rebuilding the page

`web/index.html` is generated. Edit `cmd/build/page.tmpl` instead, then run:

	go run ./cmd/build -history ../tg_history_dumper/history_2026

Chat history is not stored here. Dump it with the
[`golangua-year-in-review-2026` branch of tg_history_dumper](https://github.com/alexandear-org/tg_history_dumper/tree/golangua-year-in-review-2026).
The `-history` directory must hold the `1204859208_GolangUA` dump, `year_in_review_2026.json`, `golangua_senders.csv`
and `golangua_reactions.jsonl` with everyone who reacted. The full `history/users` file must lie next to that directory.

The builder does not create `year_in_review_2026.json`. Some numbers and titles are typed
into the template and into `cmd/build/main.go`.

The page also includes the 2025 review from `docs/2025_yearinreview_GolangUA.md`, generated with the
[`golangua-year-in-review-2025` branch of tg_history_dumper](https://github.com/alexandear-org/tg_history_dumper/tree/golangua-year-in-review-2025).

## Testing

The integration tests run the server and check the flags, the served page and `-open`.
They can be run with:

	go test ./...

They also run on every pull request and push to `main`, together with these static checks:

	go mod tidy -diff
	go vet ./...
	go fix -diff ./...

## Deploying to GitHub Pages

Each time a push to `main` changes `web/index.html` or the link preview `web/og.png`, the site is automatically deployed
by `.github/workflows/pages.yml`. The workflow can also be run manually from the
[Actions tab](https://github.com/alexandear/golangua-2026-wrapped/actions/workflows/pages.yml).
