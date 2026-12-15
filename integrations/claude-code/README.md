# Claude Code 自動表情（hooks）

Claude Code 跑在你的電腦上，和 Kindle 在同一個 Wi-Fi，所以可以直接控制。

## 設定
1. 先照 [docs/INSTALL.md](../../docs/INSTALL.md) 在 Kindle 上啟動 Agent Face，
   記下畫面顯示的 IP 與 token。
2. 在 shell profile（`~/.zshrc` / `~/.bashrc`）加入：
   ```sh
   export KINDLE_FACE_URL=http://192.168.1.50:8765
   export KINDLE_FACE_TOKEN=<token>
   ```
3. 把 [settings.example.json](settings.example.json) 的 `hooks` 合併進
   `~/.claude/settings.json`，並把 `/path/to/kindle6-agent-face` 改成你 clone 的位置。
4. 重開 Claude Code。之後事件會自動換表情：

| Claude Code 事件 | Kindle 表情 |
|---|---|
| SessionStart | idle「claude code ready」 |
| UserPromptSubmit | thinking「reading your prompt」 |
| PreToolUse | working（顯示工具名，5 秒節流避免狂刷 e-ink） |
| PostToolUse | working「tool finished」 |
| Notification | waiting「needs your input」 |
| Stop | done「turn complete」 |
| SessionEnd | sleep |

hook 腳本（[hook.py](hook.py)）永遠 exit 0、1.5 秒 timeout，
Kindle 睡著或離線也不會拖慢或弄壞 Claude Code。

手動測試：
```sh
echo '{"hook_event_name":"UserPromptSubmit"}' | python3 hook.py
python3 ../../client/kindle_face.py claude-code working "manual test"
```
