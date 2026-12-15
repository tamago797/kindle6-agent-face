# Kindle「6」系統資訊與社群改造討論（研究筆記）

> 查證日期：2026-12-15。「Kindle 6」有三種常見指涉，本專案全部支援，
> 程式會自動偵測面板尺寸，安裝方式相同。

## 1. 「Kindle 6」到底是哪一台？

| 指涉 | 機型 | 年份 | 面板 | 儲存 | 韌體上限 / 現況 |
|---|---|---|---|---|---|
| Paperwhite 第 6 代 | Kindle Paperwhite 6（PW6，Kindle 第 12 代） | 2024 | 7" Carta 1300，1264×1680，300 ppi | 16 GB（SE 32 GB） | 持續更新中；越獄看韌體版本 |
| Kindle 第 6 代 | Kindle Paperwhite 2（PW2） | 2013 | 6" Carta，758×1024，212 ppi | 2 GB（後期 4 GB），256 MB RAM | 最終韌體 5.12.2.2（2019），已停止支援 |
| 6 吋基本款 | Kindle 2024（KT6，Kindle 第 11 代） | 2024 | 6"，1072×1448，300 ppi | 16 GB | 持續更新中；越獄看韌體版本 |

PW6 規格來源：[eBookJunkies](https://ebookjunkies.org/en/ebook-readers/kindle-paperwhite-2024)、
[Engadget](https://www.engadget.com/mobile/tablets/amazons-new-kindle-paperwhite-reader-has-a-larger-screen-and-faster-page-turns-130050515.html)。
PW2 規格與最終韌體：[MobileRead Wiki](https://wiki.mobileread.com/wiki/Kindle_paperwhite_2)、
[機型序號對照](https://www.androidauthority.com/which-kindle-model-do-i-have-1073996/)。

## 2. 系統底層

- Kindle 韌體是 **Linux**（lab126 客製核心）+ Amazon 的閱讀介面（framework），
  不是 Android，**不能裝 Android App**；越獄後跑的是原生 Linux 程式與 shell script。
- USB 連電腦時看到的磁碟是 `/mnt/us`（FAT），書在 `documents/`；
  越獄生態把擴充功能放在 `/mnt/us/extensions/`。
- 畫面控制的社群標準工具是 **FBInk**（把 PNG/文字畫到 e-ink framebuffer，
  可指定 waveform 做全刷/局部刷）；舊韌體也有內建 `eips -g file.png`。
  本專案兩者都支援，自動偵測（fbink 常見路徑：`/mnt/us/libkh/bin/fbink`、
  `/mnt/us/usbnet/bin/fbink`）。
- 前光、休眠等系統狀態透過 `lipc-set-prop com.lab126.powerd ...` 控制
  （例如 `flIntensity` 亮度、`preventScreenSaver` 防休眠）。
- 5.16.3 之後的韌體改為 hard-float（armhf），之前的擴充二進位多半不能直接混用；
  本專案用 Go 靜態編譯（`CGO_ENABLED=0`），不依賴裝置上的 libc，避開這個坑。

## 3. 社群改造現況（2026-12 查證）

社群重心已從 MobileRead 論壇移到 **KindleModding**（kindlemodding.org + Discord）。
越獄方法依「機型 + 韌體 + 是否註冊 + 是否廣告版」而定，沒有萬用方法，
官方有 wizard 輸入序號前 8 碼與韌體版本幫你選：

- **PW2（第 6 代，韌體 ≤5.12.2.2）**：WinterBreak / WinterBreak2 涵蓋
  （WinterBreak 支援 2013 年 PW2 以後機型、韌體 <5.18.1）；WatchThis 支援 5.12.2.2 但會清空裝置，屬最後手段。
- **PW6 / KT6（2024 款）**：韌體越新方法越少。社群整理（2026-12）：
  WinterBreak <5.18.1、AdBreak 5.18.1–5.18.5.0.1（需廣告版）、
  Nosebleed / Sanctuary / SpiderCat / Véra 涵蓋到約 5.19.x–5.20.1（依機型）；
  再新的韌體可能暫時無公開方法。**動手前務必用 wizard 以你的序號+韌體再確認一次**，
  並先開飛航模式避免 OTA 自動更新把漏洞補掉。
- 越獄後裝程式的兩條路線：
  - **舊路線（PW2 等舊韌體）**：Hotfix（保越獄）+ MRPI + **KUAL** 啟動器，
    擴充功能是 `extensions/<name>/` 裡的 `config.xml` + `menu.json` + shell script。
  - **新路線（5.19.4+）**：KUAL 已被社群標記淘汰，改用 **scriptlet**
    （把 `.sh` 放進 `documents/`，會變成一本書，點它執行）與 **KPM** 套件管理器
    （搜尋列打 `;kpm install koreader` 這類指令）。
  - 本專案同時附 KUAL 擴充與 scriptlet，兩條路線都能啟動。
- 最常見的改造用途：**KOReader**（支援 EPUB 等更多格式）、自訂螢幕保護、
  USBNetwork（SSH）、以及把 Kindle 變成 Wi-Fi 資訊看板/dashboard
  （例如 TRMNL、homelab dashboard：Kindle 端 shell loop 抓 PNG + fbink 顯示）。
  本專案的架構就是 dashboard 路線的變形：把「抓圖」換成「本機 HTTP server 收狀態、自己畫表情」。
- 文件格式：原廠支援 AZW/AZW3/KFX/MOBI/PDF/TXT，EPUB 靠 Send to Kindle 轉檔；
  要原生讀 EPUB 等格式就是裝 KOReader。

參考：[KindleModding 安裝 KUAL & MRPI](https://kindlemodding.org/jailbreaking/Legacy/post-jailbreak/installing-kual-mrpi/)、
[KindleModding FAQ](https://kindlemodding.org/jailbreaking/Legacy/jailbreak-faq.html)、
[越獄方法對照表（中文整理）](https://moon.ankio.net/jailbreak/choose)、
[KUAL 擴充格式](https://wiki.mobileread.com/wiki/KUAL_What's_New)、
[TRMNL Kindle 看板](https://github.com/usetrmnl/trmnl-kindle)、
[舊 Kindle 變資訊看板實作筆記](https://dev.orpi.pl/turning-an-old-kindle-into-a-home-info-board/)。

## 4. 風險與注意事項

- 越獄可能違反 Amazon 使用條款、失去保固；操作錯誤有變磚風險（機率低但存在）。
  PW2 等第 8 代以前機型可備份分割區還原；新機型有 secure boot，備份還原受限。
- OTA 更新可能移除越獄或讓擴充失效：越獄後依社群指引擋 OTA / 裝 Hotfix。
- 取消註冊會清掉 `documents/`（含 KUAL/scriptlet），越獄後不要隨意 deregister。
- 本專案的 server 只提供表情/文字/圖片/亮度等固定 API，**不提供任意 shell 執行**，
  並以 token 驗證；仍請只在自家 Wi-Fi 使用，不要把埠轉發到公網。
