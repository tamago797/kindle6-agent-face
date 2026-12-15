# 安裝程序

支援機型：Kindle Paperwhite 6（PW6, 2024）、Kindle 2024 基本款（KT6）、
Kindle Paperwhite 2（PW2, Kindle 第 6 代, 2013），以及其他已越獄、
能跑 KUAL 或 scriptlet 的 Kindle。背景研究見 [RESEARCH.md](RESEARCH.md)。

## 0. 前置條件：越獄（jailbreak）

原廠 Kindle 不能跑第三方程式，必須先越獄。這一步依機型與韌體不同，
請以社群的即時指引為準，不要照舊文章硬套：

1. Kindle 開**飛航模式**（避免 OTA 更新補掉漏洞），到
   設定 → 裝置選項 → 裝置資訊，記下**序號前 8 碼**與**韌體版本**。
2. 打開 KindleModding 的 jailbreak wizard（kindlemodding.org），
   輸入序號與韌體，照它選的方法做（PW2 多半是 WinterBreak/WinterBreak2；
   PW6/KT6 依韌體可能是 WinterBreak、AdBreak、SpiderCat、Véra 等）。
3. 越獄後依指引裝 Hotfix / 擋 OTA，並確認能跑 homebrew：
   - 舊韌體：裝 MRPI + KUAL，書庫裡出現 KUAL。
   - 新韌體（5.19.4+）：確認 scriptlet 可用（`.sh` 放進 `documents/` 會變成書）。
4. （建議）裝 USBNetwork 取得 SSH，之後更新程式不用插線；
   它附帶的 `fbink` 也會被本專案自動使用。

> 風險：越獄可能違反 Amazon 條款、失去保固，操作錯誤有變磚風險。
> 先備份 `documents/` 裡的書與筆記再開始。

## 1. 取得程式

### 方法 A：下載打包好的 zip（若 repo 有 Release）
解壓後把 `extensions/` 與 `documents/` 兩個資料夾合併複製到 Kindle 磁碟根目錄。

### 方法 B：自己編譯（需要 Go 1.23+，https://go.dev/dl/）
```sh
git clone https://github.com/tamago797/kindle6-agent-face.git
cd kindle6-agent-face
./scripts/package.sh        # 產出 dist/kindle-agent-face.zip
```
或直接複製到已掛載的 Kindle：
```sh
./scripts/install-to-kindle.sh /Volumes/Kindle        # macOS
./scripts/install-to-kindle.sh /media/$USER/Kindle    # Linux
```

複製完成後 Kindle 上應有：
```
extensions/agentface/
  config.xml  menu.json  agentface.conf
  bin/start.sh  bin/stop.sh  bin/status.sh
  bin/agentface-armv7  bin/agentface-arm64
documents/AgentFace.sh
documents/AgentFace-Stop.sh
```

## 2. 設定（可選）

編輯 Kindle 上的 `extensions/agentface/agentface.conf`：
- `PORT`：控制埠，預設 8765。
- `TOKEN`：留空會自動產生並顯示在畫面上；也可自己填一組長隨機字串。
- `WIDTH/HEIGHT`：0 = 自動偵測；偵測錯誤時依機型填
  （PW6 1264×1680、KT6 1072×1448、PW2 758×1024）。
- `STOP_FRAMEWORK`：1 = 啟動時停掉閱讀介面避免蓋掉表情，停止時自動恢復。
  若你的韌體這樣會斷 Wi-Fi，改 0。
- `ANIMATE_SECONDS`：眨眼/進度點間隔，0 = 關閉。

## 3. 啟動

Kindle 連上家裡 Wi-Fi 後，二選一：
- **KUAL**：開 KUAL → Agent Face → Start Agent Face。
- **Scriptlet**：書庫裡點 `AgentFace` 這本「書」。

畫面會顯示表情與 `READY 192.168.x.x:8765`（第一次還會顯示 TOKEN）。
把 IP 與 token 記下來。停止：KUAL → Stop，或點 `AgentFace-Stop`，
或從電腦執行 `kindle_face.py --exit`；Kindle 介面會自動恢復。

> 建議在路由器把 Kindle 的 IP 綁定（DHCP 保留），IP 才不會變。
> 長期當桌上表情牌請插電，並保持 Wi-Fi 連線（關飛航模式）。

## 4. 從電腦控制

```sh
export KINDLE_FACE_URL=http://192.168.1.50:8765   # 改成你的 Kindle IP
export KINDLE_FACE_TOKEN=<畫面上顯示的 token>

python3 client/kindle_face.py muse working "searching flights"
python3 client/kindle_face.py claude-code thinking
python3 client/kindle_face.py muse done "report ready"
python3 client/kindle_face.py --state
```
或用瀏覽器開 `http://192.168.1.50:8765/`，有圖形控制台。

## 5. 接上 Claude Code（自動表情）

見 [integrations/claude-code/README.md](../integrations/claude-code/README.md)：
把 hooks 合併進 `~/.claude/settings.json` 後，
Claude Code 思考/執行工具/等待輸入/完成時 Kindle 會自動換表情。

## 6. 接上 Muse（雲端 agent）

Muse 不在你家區網內，不能直接連 Kindle 的 192.168.x.x。
用家裡一台常開的電腦/樹莓派跑 relay，再透過 Tailscale 讓 Muse 連 relay：
見 [integrations/muse/README.md](../integrations/muse/README.md) 與
[relay/relay.py](../relay/relay.py)。**不要**把 Kindle 或 relay 的埠轉發到公網。

## 故障排除

- **KUAL 看不到 Agent Face**：確認 `extensions/agentface/config.xml` 與
  `menu.json` 直接在該資料夾內（不要多一層巢狀資料夾），重開 KUAL。
- **啟動後畫面沒變**：看 Kindle 上 `extensions/agentface/agentface.log`；
  多半是沒有 fbink 也沒有 eips（裝 USBNetwork 或 KOReader 取得 fbink），
  或 `DISPLAY` 設定錯誤。
- **表情被閱讀介面蓋掉**：把 `STOP_FRAMEWORK=1`（預設），或確認
  `PREVENT_SCREENSAVER=1`。
- **連不上（timeout）**：Kindle 是否睡著/飛航模式？IP 是否變了？
  在 KUAL → Agent Face → Show status 可重新顯示 IP 與 token。
- **401 Unauthorized**：token 不對；看 `extensions/agentface/token.txt`。
- **畫面比例不對**：在 conf 手動填 `WIDTH/HEIGHT` 後重啟。
