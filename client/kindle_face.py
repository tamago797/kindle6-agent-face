#!/usr/bin/env python3
"""Control the Kindle Agent Face over Wi-Fi (stdlib only).

Setup (once):
    export KINDLE_FACE_URL=http://192.168.1.50:8765   # IP shown on the Kindle
    export KINDLE_FACE_TOKEN=<token shown on the Kindle>

Usage:
    kindle_face.py muse working "searching flights"
    kindle_face.py claude-code thinking
    kindle_face.py muse done "report ready"
    kindle_face.py --state                      # print current state
    kindle_face.py --text "TITLE" "body text"   # text screen (ASCII)
    kindle_face.py --image face.png             # any PNG (CJK text works)
    kindle_face.py --brightness 12              # front light 0-24
    kindle_face.py --exit                       # stop daemon, restore UI

Exit code is 0 on success. With --quiet, failures are silent and exit 0
(useful inside agent hooks so a sleeping Kindle never breaks the agent).
"""
import argparse
import json
import os
import sys
import urllib.error
import urllib.request

STATES = ["idle", "thinking", "working", "waiting", "done", "error", "sleep"]


def request(path, body=None, content_type="application/json", timeout=4):
    base = os.environ.get("KINDLE_FACE_URL", "http://127.0.0.1:8765").rstrip("/")
    token = os.environ.get("KINDLE_FACE_TOKEN", "")
    data = None
    headers = {"Authorization": f"Bearer {token}"}
    if body is not None:
        data = body if isinstance(body, (bytes, bytearray)) else json.dumps(body).encode()
        headers["Content-Type"] = content_type
    req = urllib.request.Request(base + path, data=data, headers=headers,
                                 method="POST" if data is not None else "GET")
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode() or "{}")


def main(argv=None):
    p = argparse.ArgumentParser(description="Kindle Agent Face client")
    p.add_argument("agent", nargs="?", choices=["muse", "claude-code", "claude"])
    p.add_argument("state", nargs="?", choices=STATES)
    p.add_argument("message", nargs="?", default="")
    p.add_argument("--state", action="store_true", dest="show_state")
    p.add_argument("--text", nargs=2, metavar=("TITLE", "BODY"))
    p.add_argument("--image", metavar="PNG")
    p.add_argument("--brightness", type=int, metavar="0-24")
    p.add_argument("--exit", action="store_true")
    p.add_argument("--quiet", action="store_true", help="never fail (for hooks)")
    args = p.parse_args(argv)

    try:
        if args.show_state:
            result = request("/state")
        elif args.text:
            result = request("/text", {"title": args.text[0], "body": args.text[1]})
        elif args.image:
            with open(args.image, "rb") as fh:
                result = request("/image", fh.read(), content_type="image/png", timeout=10)
        elif args.brightness is not None:
            result = request("/brightness", {"level": args.brightness})
        elif args.exit:
            result = request("/exit", {})
        elif args.agent and args.state:
            result = request("/face", {"agent": args.agent, "state": args.state,
                                       "message": args.message})
        else:
            p.print_help()
            return 2
    except (urllib.error.URLError, OSError, ValueError) as exc:
        if args.quiet:
            return 0
        print(f"kindle_face: cannot reach Kindle ({exc}). "
              "Check KINDLE_FACE_URL / KINDLE_FACE_TOKEN and that Agent Face is running.",
              file=sys.stderr)
        return 1
    if not args.quiet:
        print(json.dumps(result, ensure_ascii=False))
    return 0 if result.get("ok", True) else 1


if __name__ == "__main__":
    sys.exit(main())
