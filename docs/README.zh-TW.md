<div align="center">

<img src="../build/appicon.png" width="96" alt="Chatveil 圖示">

# Chatveil

**蓋在遊戲上的 Twitch 聊天室。敲門時一眼看出每則訊息來自哪一台，滑鼠還能直接點到後面的遊戲。**

[English](../README.md) · 繁體中文

<img src="assets/overview-zh-TW.png" width="860" alt="左邊是一般視窗，右邊是蓋在遊戲上的穿透模式">

</div>

---

Chatveil 是單一執行檔 `Chatveil.exe`，讓 Twitch 聊天室一直顯示在遊戲上方。實況主透過敲門等方式合併聊天室（共享聊天室）時，每則訊息前都有來源頻道的頭像。按一個快捷鍵，視窗就會變透明，滑鼠會直接穿過去。

## 功能

- **共享聊天室看得懂**：每則訊息都有來源頻道的頭像，自己的頻道是綠圈，其他是灰圈。點上方的頻道可以隱藏該台的訊息。
- **滑鼠穿透**：按 `Ctrl+Shift+F8` 讓視窗變透明，滑鼠交還給遊戲。
- **開台資訊**：觀看人數、開台時長、標題與分類，共享對象的人數也看得到。
- **聊天室名單**：可以搜尋，並標示台主、管理員、VIP 與已發言的人。
- **管理聊天室**：對訊息按右鍵即可回覆、刪除、禁言或封鎖，禁言與封鎖可以復原。只限自己或擔任管理員的頻道。
- **表情與徽章**：支援 Twitch、BTTV、FFZ、7TV，共享對象的專屬表情與徽章也會顯示。
- **自訂外觀**：字型、大小、顏色、外框、間距與背景濃度，調整時直接在你的桌面上預覽。
- **多國語言**：English、简体中文、繁體中文、Español、日本語、한국어。預設跟隨 Windows 顯示語言，也可以在設定裡切換。

<p align="center">
<img src="assets/moderation-zh-TW.png" width="300" alt="右鍵選單：回覆、刪除、禁言、封鎖">
&nbsp;&nbsp;
<img src="assets/settings-zh-TW.png" width="300" alt="設定頁，上方直接預覽穿透效果">
</p>

## 需求

- Windows 10 或 11，需要 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)（Windows 11 已內建）。
- 遊戲要用**無邊框視窗**或視窗模式。獨佔全螢幕的上方無法顯示任何視窗。

## 快速開始

1. 從[最新版本](https://github.com/a27259954/chatveil/releases/latest)**下載** `chatveil-vX.Y.Z.exe` 並執行。
2. **輸入頻道**，帳號或 twitch.tv 網址都可以，不需要登入。
3. 把視窗擺到想要的位置，按 `Ctrl+Shift+F8` 開始穿透，再按一次恢復。

關閉視窗會收到系統匣。在系統匣圖示上按右鍵可以顯示視窗、切換穿透或結束程式。

## 登入

登入是選用的，可以使用 Twitch 只開放給台主與管理員的功能：

| | 未登入 | 自己或擔任管理員的頻道 |
|---|---|---|
| 看聊天室、人數、開台時長 | ✓ | ✓ |
| 發言、回覆、刪除、禁言、封鎖 | – | ✓ |
| 聊天室名單 | 連線到聊天室的人，會有延遲；大型頻道只列出已發言的人 | Twitch 官方名單（最多 10,000 人） |
| 管理員與 VIP 標示 | 發言後才會標示 | 自己的頻道會直接標示，其他頻道要等對方發言 |

登入是在 twitch.tv 上授權，Chatveil 不會看到你的密碼。權杖存在 Windows 認證管理員，要求的權限見 [SECURITY.md](SECURITY.md)。

## 共享聊天室

聊天室合併期間，操作的影響範圍由 Twitch 決定：

| 操作 | 本台觀眾 | 別台觀眾 |
|---|---|---|
| 刪除訊息 | 所有頻道都會刪除 | 只從本台移除 |
| 禁言、封鎖 | 與平常相同 | 到共享結束為止 |
| 發言、回覆 | 一律送到所有頻道 | 一律送到所有頻道 |

Twitch 沒有公開發起或接受敲門的 API，請在 Twitch 或 OBS 上操作。

## 效能

- 訊息集中成批次更新，每秒最多 4 次，只保留最新的 200 則。
- 介面沒有動畫、模糊與大面積陰影。
- 視窗隱藏時完全不更新畫面，名單只在打開時抓取。
- 程式以低於遊戲的優先權執行。

最耗資源的是動態表情。如果遊戲很吃顯示卡，可以在設定裡關掉。

## 常見問題

**遊戲上看不到浮窗**：把遊戲從全螢幕改成無邊框視窗。

**開了穿透就點不到視窗**：再按一次快捷鍵，或在系統匣圖示上按右鍵選「切換滑鼠穿透」。

**人數或徽章突然不見**：徽章，以及未登入時的開台資訊，來自 Twitch 網頁使用的非公開介面，Twitch 改版時可能失效，請[回報問題](https://github.com/a27259954/chatveil/issues)。登入後開台資訊會改用官方 API。

**SmartScreen 跳出警告**：執行檔沒有程式碼簽章。可以先用一起發布的 `.sha256` 核對檔案，再選「其他資訊 → 仍要執行」。

**解除安裝**：如果登入過，先在設定裡登出，從系統匣結束程式，再刪除執行檔、`%APPDATA%\chatveil` 與 `%LOCALAPPDATA%\chatveil`。

## 從原始碼編譯

需要 Go 1.26 以上與 Node.js 22 以上：

```powershell
./build.ps1
```

成品在 `bin/Chatveil.exe`。參與開發請看 [CONTRIBUTING.md](CONTRIBUTING.md)（英文）。

## 出處

Chatveil 源自 Marco Schuster 的 [Ghost Chat](https://github.com/Enubia/ghost-chat)。如果需要 Twitch 以外的平台，可以看看它。原專案授權見 [NOTICE.md](../NOTICE.md)。

Chatveil 與 Twitch 沒有關聯。

## 授權

[MIT](../LICENSE) © 2026 a27259954
