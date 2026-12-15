# Muse 自動表情

Muse 執行時，Kindle 顯示 Muse 的表情（和 Claude Code 的表情不同：
Muse 是 ✦ 星芒徽章、Claude Code 是 `</>` 徽章）。

## 網路現實：Muse 不在你家區網
Muse 是雲端 agent，連不到 Kindle 的 `192.168.x.x`。兩種接法：

### 接法 A：家裡 relay + Tailscale（推薦）
1. 家裡一台常開的電腦/樹莓派跑 [relay/relay.py](../../relay/relay.py)：
   ```sh
   KINDLE_FACE_URL=http://192.168.1.50:8765 \
   KINDLE_FACE_TOKEN=<kindle token> \
   RELAY_TOKEN=<另一組長隨機字串> \
   python3 relay.py
   ```
2. 那台機器裝 Tailscale 並加入你的 tailnet；Muse 這邊也連上同一個
   Tailscale 網路（Muse 有 Tailscale 連接器）。
3. 之後 Muse 用 relay 的 tailnet 位址控制 Kindle：
   ```sh
   export KINDLE_FACE_URL=http://<relay的tailnet-ip>:8766
   export KINDLE_FACE_TOKEN=<RELAY_TOKEN>
   python3 client/kindle_face.py muse working "searching flights"
   ```
   relay 只轉發表情 API 路徑、需要自己的 token，不要把埠轉發到公網。

### 接法 B：你在本機觸發
你自己在電腦上跑 client（或把指令貼給 Muse 在你的裝置上執行）：
```sh
python3 client/kindle_face.py muse thinking
python3 client/kindle_face.py muse done "report ready"
```

## 給 Muse 的使用約定（可貼進 Muse 的記憶/技能）
> 當我要求你顯示 Kindle 表情，或任務開始/完成時，用
> `client/kindle_face.py muse <state> "<short english message>"` 控制 Kindle：
> 開始思考用 thinking、執行工具/搜尋用 working、等我回覆用 waiting、
> 完成用 done、失敗用 error。訊息用簡短英文（Kindle 內建字型不支援中文；
> 要顯示中文就先把文字畫成 PNG 再用 --image 送）。
> KINDLE_FACE_URL 與 KINDLE_FACE_TOKEN 已設定在環境變數；
> 連不上時不要重試超過一次，也不要因此中斷主要任務。
