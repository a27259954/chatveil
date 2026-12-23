# Security

| Area | Behaviour |
|---|---|
| Network | Connects only to Twitch (chat, API, images), to BTTV, FFZ and 7TV for emotes, and to the pages that you add as alert overlays. Opens no ports, and has no telemetry or update check. |
| Without a login | Chat is read anonymously. Nothing identifies you to Twitch beyond an ordinary connection. |
| Login | Optional, through Twitch's device code flow: you approve it on twitch.tv, and Chatveil never sees your password. It is a public client, so there is no client secret. |
| Permissions | Read chatters, moderators and VIPs; delete messages; time out and ban; send messages. Nothing is sent or moderated unless you do it in the window. |
| Data at rest | The login token is in the Windows Credential Manager. `%APPDATA%\chatveil\config.json` holds the channel, look, window position and the URLs of your alert overlays. Those usually contain a secret, so don't share the file. `%LOCALAPPDATA%\chatveil` holds the WebView2 profile. Chat is never written to disk. |
| Window content | Chat is rendered as text, never as HTML, under a content security policy that only allows bundled scripts. |
| Alert overlays | Each page runs in a window of its own, without access to the camera, microphone, location or clipboard. Requests from these pages to the functions of Chatveil are refused, so they can't use your Twitch login, and they receive none of its events. Their URLs are not logged, and the settings only show the host and plain words of the path. |
| Releases | Built by GitHub Actions from the tagged commit, with a SHA-256 checksum next to each exe. They are not code-signed yet. |

Logging out revokes the token. You can also disconnect Chatveil under [Twitch → Settings → Connections](https://www.twitch.tv/settings/connections).

## Reporting a vulnerability

Please report security issues privately through GitHub's **Security → Report a vulnerability** on this repository, not in public issues.
