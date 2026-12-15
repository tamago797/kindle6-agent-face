#!/usr/bin/env python3
"""LAN relay so a cloud agent (Muse) can reach the Kindle face.

Muse runs outside your home network, so it cannot POST to the Kindle's
192.168.x.x address directly. Run this tiny proxy on an always-on home
computer / Raspberry Pi, expose ONLY it to your Tailscale tailnet
(`tailscale serve` or just its tailnet IP), and Muse talks to the relay;
the relay forwards to the Kindle on the LAN.

    KINDLE_FACE_URL=http://192.168.1.50:8765 \
    KINDLE_FACE_TOKEN=<kindle token> \
    RELAY_TOKEN=<a different long random token> \
    python3 relay.py            # listens on :8766

Safety: the relay requires RELAY_TOKEN, forwards only the face API
paths, and never forwards arbitrary URLs. Do NOT port-forward it to the
public internet; Tailscale (or another VPN) is the intended transport.
"""
import json
import os
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

KINDLE = os.environ.get("KINDLE_FACE_URL", "").rstrip("/")
KINDLE_TOKEN = os.environ.get("KINDLE_FACE_TOKEN", "")
RELAY_TOKEN = os.environ.get("RELAY_TOKEN", "")
PORT = int(os.environ.get("RELAY_PORT", "8766"))
ALLOWED = {"/face", "/text", "/image", "/brightness", "/state", "/preview.png", "/health"}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):  # keep logs one-line
        print("%s %s" % (self.address_string(), fmt % args))

    def _reply(self, code, body, ctype="application/json"):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _forward(self):
        if self.path not in ALLOWED:
            return self._reply(404, b'{"ok":false,"error":"not forwarded"}')
        if RELAY_TOKEN and self.headers.get("Authorization") != f"Bearer {RELAY_TOKEN}":
            return self._reply(401, b'{"ok":false,"error":"bad relay token"}')
        length = int(self.headers.get("Content-Length") or 0)
        data = self.rfile.read(length) if length else None
        req = urllib.request.Request(
            KINDLE + self.path, data=data, method=self.command,
            headers={"Content-Type": self.headers.get("Content-Type", "application/json"),
                     "Authorization": f"Bearer {KINDLE_TOKEN}"})
        try:
            with urllib.request.urlopen(req, timeout=6) as resp:
                self._reply(resp.status, resp.read(),
                            resp.headers.get("Content-Type", "application/json"))
        except urllib.error.HTTPError as e:
            self._reply(e.code, e.read())
        except Exception as e:  # Kindle asleep / offline
            self._reply(502, json.dumps({"ok": False, "error": f"kindle unreachable: {e}"}).encode())

    do_GET = _forward
    do_POST = _forward


if __name__ == "__main__":
    if not KINDLE or not RELAY_TOKEN:
        raise SystemExit("Set KINDLE_FACE_URL, KINDLE_FACE_TOKEN and RELAY_TOKEN first.")
    print(f"relay :{PORT} -> {KINDLE} (paths: {', '.join(sorted(ALLOWED))})")
    ThreadingHTTPServer(("", PORT), Handler).serve_forever()
