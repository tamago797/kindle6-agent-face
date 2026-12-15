#!/usr/bin/env python3
"""Control Kindle Agent Face over USB (no Wi-Fi needed).

Plug the Kindle (7th gen KT2/PW3/Voyage or any jailbroken model) into
this computer; it mounts as a USB drive named "Kindle". This script
drops extensions/agentface/command.json onto that drive. The daemon on
the Kindle polls for it, applies the face, deletes the file and writes
command-result.json. The face normally changes right after you eject /
unmount the drive (while mounted, the Kindle shows the USB screen).

Usage:
  python3 kindle_usb_face.py muse working "via usb"
  python3 kindle_usb_face.py claude-code thinking
  python3 kindle_usb_face.py --kindle-dir /media/joshr/Kindle muse done
  python3 kindle_usb_face.py --text "HELLO" "usb text screen"
"""
import argparse
import glob
import json
import os
import sys


def find_kindle_dir():
    candidates = []
    for pat in ("/media/*/Kindle", "/run/media/*/Kindle", "/Volumes/Kindle",
                "/mnt/Kindle", "D:\\", "E:\\", "F:\\"):
        candidates.extend(glob.glob(pat))
    for c in candidates:
        if os.path.isdir(os.path.join(c, "extensions", "agentface")):
            return c
    return None


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("agent", nargs="?", default="muse",
                   help="muse | claude-code")
    p.add_argument("state", nargs="?", default="idle",
                   help="idle|thinking|working|waiting|done|error|sleep")
    p.add_argument("message", nargs="*", help="message shown under the face")
    p.add_argument("--kindle-dir", help="mounted Kindle drive path")
    p.add_argument("--text", nargs=2, metavar=("TITLE", "BODY"),
                   help="show a text screen instead of a face")
    args = p.parse_args()

    kindle = args.kindle_dir or find_kindle_dir()
    if not kindle:
        sys.exit("Kindle drive not found; plug it in via USB or pass --kindle-dir")
    ext = os.path.join(kindle, "extensions", "agentface")
    if not os.path.isdir(ext):
        sys.exit(f"{ext} missing; install Agent Face on the Kindle first")

    if args.text:
        cmd = {"title": args.text[0], "body": args.text[1]}
    else:
        cmd = {"agent": args.agent, "state": args.state,
               "message": " ".join(args.message)}

    tmp = os.path.join(ext, "command.json.tmp")
    dst = os.path.join(ext, "command.json")
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(cmd, f)
        f.flush()
        os.fsync(f.fileno())
    os.replace(tmp, dst)
    print(f"wrote {dst}: {cmd}")
    print("Now eject/unmount the Kindle drive; the face changes within ~2s.")


if __name__ == "__main__":
    main()
