# Contributing

Thanks for your interest! Chatveil is meant to stay small: it shows Twitch chat over a game, makes Shared Chat readable and stays out of the game's way. Before you start a larger feature, please open an issue so we can agree on the scope.

## Setup

You need Go 1.26+, Node.js 22+ and Windows. The Wails CLI is not required.

```powershell
./build.ps1
```

Checks, which CI runs too:

```powershell
npm --prefix frontend run check
go vet ./...
go test ./...
```

## Rules of the code

- **The game comes first.** No animations, blurs or large shadows. Messages reach the window in batches (4 per second at most), and nothing is drawn while it is hidden. Fetch data only while something on screen needs it.
- `internal/twitch` knows nothing about Wails. Problems for the user are a `twitch.Error` with a code, which the frontend translates.
- UI strings live in `frontend/src/lib/i18n/locales.js`, and `en` is the source. `npm run check` fails if a language lacks a key, or if a key is unknown or unused. To add a language, add it there and in `internal/lang/lang.go`.
- UI: icons with tooltips instead of explanatory text. Reuse the tokens in `frontend/src/app.css` and the parts in `frontend/src/lib/ui`.
- If you publish a fork under another name, register your own application in the [Twitch developer console](https://dev.twitch.tv/console) (client type: public) and replace `clientID` in `internal/twitch/auth.go`.

## Releases

Every push to `main` that touches code runs `.github/workflows/release.yml`, which tests the commit, builds `chatveil-v<version>.exe` and publishes a GitHub release with a SHA-256 checksum.

- **Version:** `v<VERSION>.<n>`. `VERSION` holds the minor line (for example `0.1`), and `n` counts up from the existing tags.
- **Skipped automatically:** pushes that only change Markdown, `docs/`, `LICENSE` or issue templates.
- **Skip by hand:** put `[skip release]` in the commit message.
