<div align="center">

<img src="build/appicon.png" width="96" alt="Chatveil icon">

# Chatveil

**Twitch chat over your game. See which channel every Shared Chat message comes from, and click straight through to the game.**

[![CI](https://github.com/a27259954/chatveil/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/a27259954/chatveil/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/a27259954/chatveil?sort=semver)](https://github.com/a27259954/chatveil/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/a27259954/chatveil/total?color=blue)](https://github.com/a27259954/chatveil/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/a27259954/chatveil)](go.mod)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-0078D6)](#requirements)
[![License](https://img.shields.io/github/license/a27259954/chatveil)](LICENSE)

English · [繁體中文](docs/README.zh-TW.md)

<img src="docs/assets/overview-en.png" width="860" alt="Chatveil as a normal window on the left, and see-through over a game on the right, with a subscription alert between them">

</div>

---

Chatveil is a single `Chatveil.exe` that keeps Twitch chat on top of your game. When streamers combine their chats (Shared Chat, for example after a *Drop In*), every message carries the picture of the channel it was written in. One shortcut turns the window into a see-through overlay that the mouse passes through.

## Contents

- [Features](#features)
- [Requirements](#requirements)
- [Quick start](#quick-start)
- [Logging in](#logging-in)
- [Shared Chat](#shared-chat)
- [Alert overlays](#alert-overlays)
- [Performance](#performance)
- [How it works](#how-it-works)
- [FAQ](#faq)
- [Building from source](#building-from-source)
- [Contributing](#contributing)

## Features

| | |
|---|---|
| 🚪 **Readable Shared Chat** | The channel's picture on every message, ringed in green for yours and gray for the others. Click a channel at the top to hide its messages. |
| 👻 **Click-through** | `Ctrl+Shift+F8` makes the window see-through and hands the mouse back to the game. |
| 📊 **Stream at a glance** | Viewers, uptime, title and category, also for the channels you share chat with. |
| 👥 **Chatter list** | Searchable, with the broadcaster, moderators, VIPs and everyone who has written something marked. |
| 🔨 **Moderation** | Right-click a message to reply, delete, time out or ban, with undo. Only in channels that you own or moderate. |
| 😀 **Emotes and badges** | Twitch, BTTV, FFZ and 7TV, including those of the other channels in a Shared Chat. |
| 🔔 **Alert overlays** | The alert box or goals that your viewers see, on top of your game, in as many layers as you like. They snap into place, and each has its own volume. Works with the browser source URLs of Streamlabs, StreamElements and Twitch, among others. |
| 🎨 **Your look** | Font, size, colors, outline, spacing and background strength, in a settings window of its own. The chat window previews every change. |
| 🌐 **Localized** | English, 简体中文, 繁體中文, Español, 日本語, 한국어. Follows the Windows display language, or pick one in the settings. |

<p align="center">
<img src="docs/assets/moderation-en.png" width="282" alt="Right-click menu with reply, delete, time out and ban">
<img src="docs/assets/settings-en.png" width="541" alt="Settings window with a list of alert overlays">
</p>

## Requirements

- Windows 10 or 11 with the [WebView2 runtime](https://developer.microsoft.com/microsoft-edge/webview2/). Windows 11 already includes it.
- A game that runs in **borderless** or windowed mode. Nothing can be drawn over exclusive fullscreen.

## Quick start

1. **Download** `chatveil-vX.Y.Z.exe` from the [latest release](https://github.com/a27259954/chatveil/releases/latest) and run it.
2. **Enter a channel**, as a name or a twitch.tv link. No account is needed.
3. Put the window where you want it and press `Ctrl+Shift+F8`. Press it again to get the window back.

Closing the window hides it in the tray. Right-click the tray icon to show it, toggle click-through, open the settings or quit.

## Logging in

Logging in is optional. It adds what Twitch only gives to broadcasters and moderators:

| | Without a login | In a channel you own or moderate |
|---|---|---|
| Read chat, viewers, uptime | ✓ | ✓ |
| Write, reply, delete, time out, ban | – | ✓ |
| Chatter list | People connected to chat, with a delay. Large channels only list people who have written something. | Twitch's full list (up to 10,000 people) |
| Moderator and VIP marks | Once they have written something | Right away in your own channel, otherwise once they have written something |

You approve the login on twitch.tv, so Chatveil never sees your password. The token is kept in the Windows Credential Manager. See [docs/SECURITY.md](docs/SECURITY.md) for the permissions it asks for.

## Shared Chat

Twitch decides how far an action reaches while chats are combined:

| Action | On a viewer of your channel | On a viewer of another channel |
|---|---|---|
| Delete a message | Removed from every channel | Only removed from your chat |
| Time out or ban | As usual | Only until the Shared Chat ends |
| Write or reply | Always sent to every channel | Always sent to every channel |

Twitch has no public API to start or accept a *Drop In*, so do that on Twitch or in OBS.

## Alert overlays

1. Copy the URL that you use as **browser source in OBS**, and add it in the settings under *Alert overlays*. You can add as many as you like, and paste several at once.
2. While the details of a layer are open, drag its frame on the screen to where you want the alerts. It snaps to the screen edges and center, and to other layers. Close the details, and the mouse passes through it again.
3. Send a test alert from the website of the provider.

- Overlays are layers: the first one in the list is in front. Give them names to tell them apart, and open several to line them up.
- The page keeps its *page width* and is scaled to the window, like a browser source in OBS.
- Each overlay has its own volume. It starts at 0: if OBS records your desktop sound, viewers would hear the alert twice.
- *Hide from capture* leaves the alerts out of screen captures, so viewers don't see them twice either.
- Overlays work without a channel or a login, and stay when you hide the chat window.

Treat these URLs like passwords. Chatveil only shows the harmless part of them, and keeps the pages away from its own functions and your login.

## Performance

Chatveil is built to stay out of the game's way:

- Messages are drawn in batches, 4 times per second at most, and only the latest 200 are kept.
- The interface has no animations, blurs or shadows that keep the graphics card busy.
- Nothing is drawn while the window is hidden, and the chatter list is only fetched while it is open.
- The program runs at a lower priority than the game.

Every alert overlay is a web page of its own, and costs what that page costs. Turn off the ones you don't need.

Apart from that, animated emotes cost the most by far. If a game needs everything your graphics card has, turn them off in the settings.

## How it works

```mermaid
flowchart LR
  T[Twitch IRC] -- messages + source channel --> S[internal/twitch]
  G[Twitch website API] -- stream info · Shared Chat --> S
  H[Twitch Helix API<br/>after login] -- chatters · moderation --> S
  E[BTTV · FFZ · 7TV] -- emotes --> S
  S -- 4 batches/s --> A[app.go]
  A <-- Wails v3 --> U[Svelte window]
```

| Package | Responsibility |
|---|---|
| `internal/twitch` | Chat connection, stream info, Shared Chat, chatter list, moderation and login. |
| `internal/config` | Settings in `%APPDATA%\chatveil\config.json`. |
| `internal/lang` | Language resolution and tray strings. |
| `internal/hotkey`, `internal/fonts` | Global shortcut and installed fonts. |
| `overlay.go`, `overlay.js`, `snap.go` | Alert overlays: their windows, the script for scaling and volume, and snapping. |
| `app.go`, `window.go`, `settings.go`, `tray.go` | The API used by the UI, the chat and settings windows, and the tray menu. |
| `frontend/` | Svelte 5 with [Bits UI](https://bits-ui.com) and plain CSS. Strings are in `src/lib/i18n/locales.js`. |

## FAQ

<details>
<summary><b>The overlay doesn't show over my game.</b></summary>

Switch the game from fullscreen to borderless (often called *borderless windowed*).
</details>

<details>
<summary><b>Click-through is on and I can't reach the window.</b></summary>

Press the shortcut again, or right-click the tray icon and choose **Toggle click-through**.
</details>

<details>
<summary><b>The shortcut can't be used.</b></summary>

Another program has taken it. Pick a different one in the settings, with Ctrl, Alt or Shift.
</details>

<details>
<summary><b>Viewer counts or badges stopped working.</b></summary>

Badges, and stream info without a login, come from the API that the Twitch website uses. It is not documented and can change without notice. Please [open an issue](https://github.com/a27259954/chatveil/issues). Stream info keeps working if you log in.
</details>

<details>
<summary><b>Windows SmartScreen warns about the exe.</b></summary>

Release builds are not code-signed. Check the file against the `.sha256` file published next to it, then choose *More info → Run anyway*.
</details>

<details>
<summary><b>How do I uninstall it?</b></summary>

Log out in the settings if you have logged in, quit from the tray, then delete the exe, `%APPDATA%\chatveil` and `%LOCALAPPDATA%\chatveil`.
</details>

## Building from source

Requirements: Go 1.26+ and Node.js 22+.

```powershell
./build.ps1
```

The output is `bin/Chatveil.exe`. The first build takes longer, because it also compiles the Wails tool that embeds the icon.

Every push to `main` publishes a release automatically. See [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md#releases).

## Contributing

Issues and PRs are welcome. Please read [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md) first: the project deliberately stays small. Report security problems privately as described in [docs/SECURITY.md](docs/SECURITY.md).

## Credits

Chatveil started out from [Ghost Chat](https://github.com/Enubia/ghost-chat) by Marco Schuster. If you need more than Twitch, or another platform, have a look at it. See [NOTICE.md](NOTICE.md) for its license.

Chatveil is not affiliated with Twitch.

## License

[MIT](LICENSE) © 2026 a27259954
