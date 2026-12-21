# Kindle Agent Face — 讓 Muse / Claude Code 在 Kindle 上顯示表情

把一台越獄後的 Kindle 變成 AI agent 的桌上表情牌：
**Muse 執行時顯示 Muse 的表情（✦），Claude Code 執行時顯示 Claude Code 的表情（`</>`）**，
思考、執行工具、等待輸入、完成、錯誤、睡覺各有不同臉，
全部透過 Wi-Fi 用簡單的 HTTP API 控制。

支援機型（程式自動偵測面板尺寸）：
- **Kindle 第 7 代**：Paperwhite 3（PW3, 2015, 1072×1448）、Voyage（KV, 2014, 1072×1448）、
  Kindle 基本款 2014（KT2, 600×800，無前光）— 越獄與安裝步驟見下方專節
- **Kindle Paperwhite 6**（PW6, 2024, 7", 1264×1680）
- **Kindle 2024 基本款**（KT6, 6", 1072×1448）
- **Kindle Paperwhite 2**（PW2, Kindle 第 6 代, 2013, 758×1024）

系統資訊與社群改造討論的查證筆記：[docs/RESEARCH.md](docs/RESEARCH.md)

## 運作方式

```
Muse（雲端）──Tailscale──> 家裡 relay ──┐
Claude Code（本機 hooks）───────────────┼──Wi-Fi HTTP──> Kindle 上的 agentface daemon
手機/電腦瀏覽器控制台 ──────────────────┘                    │ 渲染表情 PNG
                                                            └─> FBInk / eips 畫到 e-ink
```

- Kindle 端是一個 Go 靜態編譯的小 daemon（無 libc 依賴，避開 soft/hard-float 韌體差異），
  以 KUAL 擴充或 scriptlet 啟動，表情用幾何圖形即時渲染，不需要圖片資產。
- 狀態：`idle / thinking / working / waiting / done / error / sleep`，
  含眨眼與進度點動畫（局部刷新 + 定期全刷清殘影）。
- API 有 token 驗證、無任意指令執行；另有 `/text`、`/image`（中文畫成 PNG 送）、
  `/brightness`、`/preview.png` 與瀏覽器控制台。詳見 [docs/API.md](docs/API.md)。

## Kindle 第 7 代：越獄與安裝步驟

第 7 代有三台，步驟相同，先確認你的是哪一台
（設定 → 裝置選項 → 裝置資訊，看序號前 4 碼與韌體版本）：

| 機型 | 代號 | 序號開頭 | 面板 | 最終韌體 |
|---|---|---|---|---|
| Paperwhite 3（2015） | PW3 | `G090…` | 1072×1448，有前光 | 5.16.2.1.1 |
| Voyage（2014） | KV | `B013/9013/B053/B054…` | 1072×1448，有前光 | 5.13.6 |
| Kindle 基本款（2014） | KT2 | `B0C6/90C6/B0DD/90DD` | 600×800，無前光 | 5.12.2.2 |

三台的韌體都 ≤5.16.2.1.1 且已停止更新，社群目前推薦的越獄是
**WinterBreak2**（韌體 <5.16.4 可用、不需註冊 Amazon 帳號）；
若 WinterBreak2 失敗且裝置已註冊，改用原版 **WinterBreak**。
以下步驟整理自 KindleModding 官方指引（2026-12 查證），
動手前請再對照一次原文，方法可能更新：
[WinterBreak2](https://kindlemodding.org/jailbreaking/WinterBreak2/)、
[WinterBreak](https://kindlemodding.org/jailbreaking/WinterBreak/)、
[機型表](https://kindlemodding.org/kindle-hacking/models-table.html)。

> 風險：越獄可能違反 Amazon 使用條款、失去保固，操作錯誤有變磚風險。
> 先把 `documents/` 裡的書與筆記備份到電腦，電量充到 50% 以上再開始。

### 步驟 0：準備
1. Kindle 開**飛航模式**，先不要連 Wi-Fi（避免 OTA 更新干擾）。
2. 記下序號前 8 碼與韌體版本；到 kindlemodding.org 的 jailbreak wizard
   輸入確認方法（預期結果：WinterBreak2）。
3. 依官方指引把 Kindle 儲存空間**填滿到只剩約 50 MB**
   （放幾個大檔案即可），讓 OTA 更新下載不下來；越獄完成後再刪掉。

### 步驟 1：WinterBreak2 越獄（首選）
> Kindle 接在 Raspberry Pi (Raspbian) 上時，可用本專案腳本自動做步驟 0 的填充
> 與解壓：`./scripts/pi-stage.sh stage ~/wb2.zip`，越獄後
> `./scripts/pi-stage.sh cleanup kindle-agent-face.zip` 清填充檔並安裝。
1. 電腦下載官方 `wb2.zip`，USB 連接 Kindle，把內容解壓到 Kindle 磁碟**根目錄**
   （根目錄應出現 `winterbreak2` 資料夾）。
2. 安全退出並拔線，關閉飛航模式，連上家裡 Wi-Fi。
3. 開 Kindle 的**實驗瀏覽器**（選單 → 實驗瀏覽器，或
   設定 → 裝置選項 → 進階 → 實驗瀏覽器），前往 `https://penguins184.xyz/wb2`。
4. 按頁面上的 **Jailbreak** 按鈕，等待對話框跑完（畫面會出現文字並重啟介面）。
5. 驗證：搜尋列輸入 `;log`，有訊息跳出即越獄成功；
   `documents/` 裡通常會出現 `JAILBROKEN.txt`。
6. 刪掉步驟 0 的填充檔案，以及根目錄任何殘留的 `.bin` 更新檔。
   WinterBreak2 會一併裝好 Hotfix 並擋下 OTA 更新。

### 步驟 1（備案）：WinterBreak 越獄（需已註冊 Amazon 帳號）
1. 飛航模式開啟 → 重開機 → USB 連電腦，把 `WinterBreak.tar.gz` 先在電腦解壓，
   再把檔案複製到 Kindle 根目錄（**含隱藏資料夾 `.active_content_sandbox`**，
   macOS/Linux 注意不要漏掉）。
2. 退出拔線，點主畫面購物車圖示開 Kindle 商店，提示時按 Yes 關閉飛航模式。
3. Mesquito 載入後點 WinterBreak 圖示，等約 30 秒，畫面跑文字並重啟介面。
4. 之後同 WinterBreak2 的驗證與清理步驟。

### 步驟 2：裝 KUAL + MRPI（啟動器）
第 7 代韌體走舊路線，用 KUAL 啟動本專案（scriptlet 也可，見步驟 3）：
1. 依 [KindleModding 安裝 KUAL & MRPI](https://kindlemodding.org/jailbreaking/Legacy/post-jailbreak/installing-kual-mrpi/)
   下載 MRPI 與 KUAL（第 7 代選 PEKI 版：`KUAL.sh` + `KUAL.jar`）。
2. USB 連電腦：MRPI 解壓出的 `extensions/`、`mrpackages/` 合併複製到 Kindle 根目錄；
   `KUAL.sh`、`KUAL.jar` 放進 `documents/`。
3. 退出拔線，書庫裡點 KUAL，確認能打開選單。
   （若越獄流程已附 KPM，也可搜尋列打 `;kpm update` 後用 KPM 裝套件；
   KOReader、USBNetwork 都可順便裝，USBNetwork 附帶的 `fbink` 會被本專案自動使用。）

### 步驟 3：安裝 Agent Face
1. 取得安裝包：下載 Release 的 `kindle-agent-face.zip`，或自己編譯打包：
   ```sh
   git clone https://github.com/tamago797/kindle6-agent-face.git
   cd kindle6-agent-face && ./scripts/package.sh   # 產出 dist/kindle-agent-face.zip
   ```
2. USB 連電腦，把 zip 解壓出的 `extensions/` 與 `documents/` 合併複製到 Kindle 根目錄，
   確認有 `extensions/agentface/`（含 `bin/agentface-armv7`）與 `documents/AgentFace.sh`。
3. （可選）編輯 `extensions/agentface/agentface.conf`：
   第 7 代面板自動偵測即可；偵測不對時 PW3/Voyage 填 `WIDTH=1072 HEIGHT=1448`，
   KT2 填 `WIDTH=600 HEIGHT=800`。`TOKEN` 留空會自動產生並顯示在畫面上。

### 步驟 4：啟動與控制
1. Kindle 連 Wi-Fi，KUAL → Agent Face → **Start Agent Face**
   （或點書庫裡的 `AgentFace` scriptlet）。
2. 畫面顯示表情與 `READY 192.168.x.x:8765`（第一次含 TOKEN），記下 IP 與 token。
   建議在路由器綁定 Kindle 的 IP（DHCP 保留），長期使用請插電。
3. 電腦上控制：
   ```sh
   export KINDLE_FACE_URL=http://192.168.1.50:8765   # 改成你的 Kindle IP
   export KINDLE_FACE_TOKEN=<畫面上的 token>
   python3 client/kindle_face.py muse working "searching flights"
   python3 client/kindle_face.py claude-code thinking
   python3 client/kindle_face.py muse done "report ready"
   ```
   或瀏覽器開 `http://192.168.1.50:8765/` 用圖形控制台。
畫面下方會顯示今天/明天的氣象預報（Open-Meteo，每 30 分鐘更新，
   預設高雄，可在 agentface.conf 改 WEATHER_LAT/LON 或 WEATHER=0 關閉）。
4. 旋轉：**連點畫面 4 下**順時針轉 90°，一直連點就依序轉四個方向。
5. 停止：**連點畫面 5 下**（3 秒內）即可結束並恢復 Kindle 介面；
   或 KUAL → Agent Face → Stop，或點 `AgentFace-Stop`，
   或 `python3 client/kindle_face.py --exit`；Kindle 介面會自動恢復。

### USB 連線控制（不用 Wi-Fi）
第 7 代 Kindle 用 USB 接電腦會變成一個名為 `Kindle` 的磁碟。
Agent Face 執行中時，把指令檔丟進磁碟就能控制表情：

```sh
python3 client/kindle_usb_face.py muse working "via usb"
python3 client/kindle_usb_face.py claude-code thinking
python3 client/kindle_usb_face.py --text "HELLO" "usb text screen"
# 找不到磁碟時手動指定：--kindle-dir /media/joshr/Kindle
```

原理：腳本在磁碟的 `extensions/agentface/` 寫入 `command.json`，
daemon 每 2 秒檢查一次，套用表情後刪掉指令檔並寫回
`command-result.json`。也可以自己寫檔案，格式：
`{"agent":"muse","state":"working","message":"hi"}` 或純文字
`muse working hi`。

注意：USB 掛載期間 Kindle 顯示 USB 畫面，**表情通常在退出/卸載
磁碟後約 2 秒才會變**（vfat 快取也可能讓 Kindle 晚一點才看到檔案）。
若裝了 USBNetwork 並啟用，同一套 HTTP API 也能直接走 USB 網路
（畫面會多顯示 `USB 192.168.15.244:8765` 之類的位址）。

### 步驟 5：自動化
- Claude Code：[integrations/claude-code](integrations/claude-code/README.md)（hooks 自動換表情）
- Muse：[integrations/muse](integrations/muse/README.md)（relay + Tailscale）

### 第 7 代常見問題
- **實驗瀏覽器打不開 wb2 頁面**：確認 Wi-Fi 有網路、網址打對、重開機再試；
  仍不行且已註冊，改走 WinterBreak 備案。
- **KUAL 看不到 Agent Face**：確認 `extensions/agentface/config.xml` 與 `menu.json`
  直接在該資料夾內（不要多一層巢狀），重開 KUAL。
- **啟動後畫面沒變**：看 `extensions/agentface/agentface.log`；
  多半是找不到 fbink/eips（裝 USBNetwork 或 KOReader 取得 fbink）。
- **KT2 沒有前光**：`/brightness` 會回報失敗，屬正常，不影響表情。
- 其他機型（PW6/KT6/PW2）的安裝差異見 [docs/INSTALL.md](docs/INSTALL.md)。

## 專案結構

```
cmd/agentface/            Kindle 端 daemon 入口（+ render 預覽指令）
internal/face/            表情渲染（幾何繪圖 + 內建 5x7 點陣字型）
internal/server/          HTTP API、FBInk/eips 顯示、瀏覽器控制台
kindle/extensions/agentface/  KUAL 擴充（config.xml/menu.json/start/stop/status）
kindle/documents/         scriptlet 啟動器（新韌體）
client/                   電腦端控制工具（Python / curl）
integrations/claude-code/ Claude Code hooks
integrations/muse/        Muse 接入說明與使用約定
relay/                    雲端 agent → 家裡 Kindle 的 LAN relay
scripts/                  build / package / install-to-kindle
docs/                     RESEARCH（系統與社群查證）/ INSTALL / API
```

## 開發

```sh
make test      # go vet + go test + python/sh 語法檢查
make preview   # 渲染全部表情到 dist/previews/
make package   # 編譯 armv7+arm64 並打包 dist/kindle-agent-face.zip
```

本機試跑（不需 Kindle，`DISPLAY=none` 只跑 API 與預覽）：
```sh
AGENTFACE_DISPLAY=none AGENTFACE_TOKEN=test ./dist/agentface-host &
curl -X POST localhost:8765/face -H "Authorization: Bearer test" \
  -H "Content-Type: application/json" \
  -d '{"agent":"muse","state":"working","message":"hello"}'
# 瀏覽器開 http://localhost:8765/ 看控制台與預覽
```

## 注意

- 越獄可能違反 Amazon 條款、失去保固；先備份再操作，方法以
  kindlemodding.org 即時指引為準。
- 只在自家 Wi-Fi / Tailscale 使用，不要把埠轉發到公網。
- 表情訊息為英數字（內建字型）；中文請用 `/image` 送 PNG。

## License

MIT
