# Wi-Fi 控制 API

Base URL：`http://<kindle-ip>:8765`
驗證：除 `/health` 與控制台首頁外，都要帶
`Authorization: Bearer <token>`（或 `X-AgentFace-Token: <token>`）。
回應皆為 JSON，`ok: true/false`。

## POST /face — 顯示表情
```sh
curl -X POST http://192.168.1.50:8765/face \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"agent":"muse","state":"working","message":"searching flights"}'
```
- `agent`：`muse` | `claude-code`（別名 `claude`）。省略 = 沿用上一個。
- `state`：`idle` 待機、`thinking` 思考、`working` 執行中、
  `waiting` 等待輸入、`done` 完成、`error` 錯誤、`sleep` 睡覺
  （別名：success→done、tool/running→working、ready→idle 等）。
- `message`：顯示在表情下方的短訊息（英數字，內建點陣字型；最長 140 字）。
  中文請改用 `/image` 在電腦端把文字畫成 PNG 再送。
- 也接受 form 參數：`curl -d "agent=muse&state=done&message=ok" .../face`

## GET /state — 目前狀態
回傳 agent/state/message、面板尺寸、display 方式、uptime。

## GET /preview.png — 目前畫面 PNG
控制台與除錯用；回傳最後一次畫到 e-ink 的圖。

## POST /text — 文字畫面（ASCII）
```json
{"title": "BUILD DONE", "body": "all tests passed\nready to deploy"}
```

## POST /image — 顯示任意 PNG
Body 直接放 PNG 檔案內容（`Content-Type: image/png`），
會等比縮放置中到面板。中文訊息、圖表、QR code 都走這條。
```sh
curl -X POST http://192.168.1.50:8765/image \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: image/png" \
  --data-binary @notice.png
```

## POST /brightness — 前光亮度
```json
{"level": 12}
```
`level` 0–24，透過 `lipc-set-prop com.lab126.powerd flIntensity`（best effort）。

## POST /exit — 停止並恢復 Kindle 介面
Daemon 結束前會執行 restore 指令（重啟 framework、解除防休眠）。

## GET /health — 健康檢查（免 token）
`{"ok":true,"version":"1.0.0","service":"kindle-agent-face"}`

## GET / — 圖形控制台
手機/電腦瀏覽器開首頁，輸入 token 後點按鈕控制，附即時預覽。

## 安全模型
- 固定 API、無任意指令執行；token 以 constant-time 比較。
- 只設計給自家 Wi-Fi / Tailscale 使用。**不要**做 port forwarding 到公網。
- Muse 等雲端 agent 請透過家裡的 relay + Tailscale 連入（見 relay/）。

## USB 指令檔（不用 Wi-Fi）
Daemon 每 2 秒檢查 `extensions/agentface/command.json`
（`AGENTFACE_COMMAND_FILE` 可改路徑）。Kindle 用 USB 接電腦變成磁碟後，
把指令檔寫進去、退出磁碟，表情約 2 秒後套用，指令檔會被刪除並在
同資料夾寫回 `command-result.json`。

```json
{"agent":"muse","state":"working","message":"via usb"}
{"title":"HELLO","body":"text screen"}
```
也接受純文字一行：`muse working via usb`。
電腦端工具：`client/kindle_usb_face.py`。裝了 USBNetwork 時，
HTTP API 同樣可經 USB 網路介面（usb0）存取。
