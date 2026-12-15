# Kindle Agent Face — 讓 Muse / Claude Code 在 Kindle 上顯示表情

把一台越獄後的 Kindle 變成 AI agent 的桌上表情牌：
**Muse 執行時顯示 Muse 的表情（✦），Claude Code 執行時顯示 Claude Code 的表情（`</>`）**，
思考、執行工具、等待輸入、完成、錯誤、睡覺各有不同臉，
全部透過 Wi-Fi 用簡單的 HTTP API 控制。

支援「Kindle 6」的三種指涉，程式自動偵測面板：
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

## 快速開始

1. **越獄**：依機型+韌體用 KindleModding wizard 選方法（見 [docs/INSTALL.md](docs/INSTALL.md) 第 0 節）。
2. **安裝**：下載 Release 的 zip 解壓到 Kindle 根目錄，或自己編譯：
   ```sh
   git clone https://github.com/tamago797/kindle6-agent-face.git
   cd kindle6-agent-face && ./scripts/package.sh
   ```
3. **啟動**：Kindle 連 Wi-Fi 後，KUAL → Agent Face → Start，
   或點書庫裡的 `AgentFace`（scriptlet）。畫面會顯示 IP 與 token。
4. **控制**：
   ```sh
   export KINDLE_FACE_URL=http://192.168.1.50:8765
   export KINDLE_FACE_TOKEN=<畫面上的 token>
   python3 client/kindle_face.py muse working "searching flights"
   python3 client/kindle_face.py claude-code thinking
   python3 client/kindle_face.py muse done "report ready"
   ```
5. **自動化**：
   - Claude Code：[integrations/claude-code](integrations/claude-code/README.md)（hooks 自動換表情）
   - Muse：[integrations/muse](integrations/muse/README.md)（relay + Tailscale）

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
