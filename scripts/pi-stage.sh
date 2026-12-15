#!/usr/bin/env bash
# pi-stage.sh — 在 Raspberry Pi (Raspbian) 上準備 Kindle 越獄檔案
#
# 用法:
#   ./pi-stage.sh stage    [wb2.zip 路徑]     # 填滿空間擋 OTA + 放 WinterBreak2
#   ./pi-stage.sh cleanup [kindle-agent-face.zip 路徑]
#                                             # 越獄後: 刪填充檔 + 安裝 Agent Face
#   ./pi-stage.sh status                      # 只看 Kindle 掛載與韌體資訊
#
# Kindle 需先用 USB 連到 Pi 並掛載 (Raspbian 桌面通常自動掛到 /media/$USER/Kindle)。
# 可用環境變數 KINDLE_DIR 指定掛載路徑。
# wb2.zip 請從 https://kindlemodding.org/jailbreaking/WinterBreak2/ 下載後傳入路徑。
set -euo pipefail

LEAVE_FREE_MB="${LEAVE_FREE_MB:-60}"   # 越獄前保留的可用空間 (擋 OTA 下載)

die() { echo "錯誤: $*" >&2; exit 1; }

find_kindle() {
  if [ -n "${KINDLE_DIR:-}" ]; then echo "$KINDLE_DIR"; return; fi
  for d in "/media/$USER/Kindle" /media/*/Kindle /mnt/kindle /run/media/*/Kindle; do
    [ -d "$d/documents" ] && { echo "$d"; return; }
  done
  # 用 lsblk 找標籤含 Kindle 的掛載點
  lsblk -o LABEL,MOUNTPOINT -nr 2>/dev/null | awk 'tolower($1) ~ /kindle/ && $2 != "" {print $2; exit}'
}

KINDLE="$(find_kindle || true)"
[ -n "$KINDLE" ] && [ -d "$KINDLE/documents" ] || die "找不到已掛載的 Kindle。確認 USB 已連接且 Kindle 畫面顯示 USB 模式, 或用 KINDLE_DIR=/path 指定。"
echo "Kindle 掛載點: $KINDLE"
if [ -f "$KINDLE/system/version.txt" ]; then
  echo "韌體: $(head -1 "$KINDLE/system/version.txt")"
fi
df -h "$KINDLE" | tail -1

free_mb() { df -Pk "$KINDLE" | awk 'NR==2 {print int($4/1024)}'; }

confirm() {
  read -r -p "$1 [y/N] " ans
  case "$ans" in y|Y|yes|YES) ;; *) echo "已取消。"; exit 0;; esac
}

cmd_stage() {
  local wb2="${1:-${WB2_ZIP:-}}"
  [ -n "$wb2" ] && [ -f "$wb2" ] || die "請提供 wb2.zip 路徑: ./pi-stage.sh stage ~/wb2.zip (從 kindlemodding.org WinterBreak2 頁面下載)"
  echo "目前可用空間: $(free_mb) MB, 目標保留約 ${LEAVE_FREE_MB} MB"
  confirm "將在 Kindle 上建立填充檔並解壓 WinterBreak2, 繼續?"
  # 1. 填滿空間擋 OTA
  mkdir -p "$KINDLE/fill_disk"
  local i=0
  while [ "$(free_mb)" -gt $((LEAVE_FREE_MB + 50)) ]; do
    i=$((i+1))
    echo "建立填充檔 fill_disk/filler-$i.bin (500MB)..."
    dd if=/dev/zero of="$KINDLE/fill_disk/filler-$i.bin" bs=1M count=500 status=none
    sync
  done
  local remain=$(( $(free_mb) - LEAVE_FREE_MB ))
  if [ "$remain" -gt 0 ]; then
    i=$((i+1))
    dd if=/dev/zero of="$KINDLE/fill_disk/filler-$i.bin" bs=1M count="$remain" status=none
    sync
  fi
  echo "填充完成, 可用空間: $(free_mb) MB"
  # 2. 清掉殘留更新檔
  rm -f "$KINDLE"/*.bin "$KINDLE"/update.bin.tmp.partial 2>/dev/null || true
  # 3. 解壓 WinterBreak2 到根目錄
  command -v unzip >/dev/null || die "Pi 上沒有 unzip, 先跑: sudo apt install -y unzip"
  unzip -o -q "$wb2" -d "$KINDLE"
  [ -d "$KINDLE/winterbreak2" ] || die "解壓後沒看到 winterbreak2 資料夾, 確認 wb2.zip 是否正確"
  sync
  echo
  echo "準備完成。接下來在 Kindle 上操作:"
  echo "  1. 安全退出 USB (Pi 上: udisksctl unmount -b <裝置> 或桌面右鍵退出), 拔線"
  echo "  2. 關閉飛航模式, 連上家裡 Wi-Fi"
  echo "  3. 實驗瀏覽器開 https://penguins184.xyz/wb2 , 按 Jailbreak"
  echo "  4. 搜尋列輸入 ;log 驗證; documents/ 出現 JAILBROKEN.txt"
  echo "  5. 再 USB 連回 Pi, 跑: ./pi-stage.sh cleanup kindle-agent-face.zip"
}

cmd_cleanup() {
  local zip="${1:-}"
  confirm "將刪除 Kindle 上的填充檔與殘留更新檔${zip:+ 並安裝 Agent Face}, 繼續?"
  rm -rf "$KINDLE/fill_disk"
  rm -f "$KINDLE"/*.bin "$KINDLE"/update.bin.tmp.partial 2>/dev/null || true
  if [ -f "$KINDLE/documents/JAILBROKEN.txt" ]; then
    echo "確認越獄標記: documents/JAILBROKEN.txt 存在"
  else
    echo "警告: 沒看到 documents/JAILBROKEN.txt, 請先在 Kindle 搜尋列打 ;log 確認越獄成功"
  fi
  if [ -n "$zip" ]; then
    [ -f "$zip" ] || die "找不到 $zip"
    command -v unzip >/dev/null || die "Pi 上沒有 unzip, 先跑: sudo apt install -y unzip"
    unzip -o -q "$zip" -d "$KINDLE"
    [ -f "$KINDLE/extensions/agentface/bin/agentface-armv7" ] || die "安裝後找不到 agentface-armv7, 確認 zip 是否正確"
    echo "Agent Face 已安裝到 extensions/agentface/"
  fi
  sync
  echo "可用空間: $(free_mb) MB"
  echo "接下來: 退出 USB -> Kindle 連 Wi-Fi -> KUAL -> Agent Face -> Start (或點書庫 AgentFace)"
}

case "${1:-status}" in
  stage)   shift; cmd_stage "$@" ;;
  cleanup) shift; cmd_cleanup "$@" ;;
  status)  echo "可用空間: $(free_mb) MB"; ls "$KINDLE" ;;
  *) die "用法: $0 stage|cleanup|status" ;;
esac
