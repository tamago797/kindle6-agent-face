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

Auto-discovery: phone hotspots and DHCP hand the Kindle a new IP now and
then. When forwarding fails, the relay scans its local /24 subnets for a
host answering /health as kindle-agent-face, switches to that address,
persists it back to the env file (AGENTFACE_RELAY_ENV, default
~/.config/agentface-relay.env when it exists), and retries once.
Set KINDLE_AUTODISCOVER=0 to disable.

Safety: the relay requires RELAY_TOKEN, forwards only the face API
paths, and never forwards arbitrary URLs. Do NOT port-forward it to the
public internet; Tailscale (or another VPN) is the intended transport.
"""
import concurrent.futures
import ipaddress
import json
import os
import socket
import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

KINDLE = os.environ.get("KINDLE_FACE_URL", "").rstrip("/")
KINDLE_TOKEN = os.environ.get("KINDLE_FACE_TOKEN", "")
RELAY_TOKEN = os.environ.get("RELAY_TOKEN", "")
PORT = int(os.environ.get("RELAY_PORT", "8766"))
AUTODISCOVER = os.environ.get("KINDLE_AUTODISCOVER", "1") != "0"
ENV_FILE = os.environ.get(
    "AGENTFACE_RELAY_ENV",
    os.path.expanduser("~/.config/agentface-relay.env"))
ALLOWED = {"/face", "/text", "/image", "/brightness", "/state", "/preview.png", "/health"}

_lock = threading.Lock()


def _local_subnets():
    """Private IPv4 /24s this host sits on (skips Tailscale CGNAT)."""
    nets = set()
    try:
        infos = socket.getaddrinfo(socket.gethostname(), None, socket.AF_INET)
        addrs = {i[4][0] for i in infos}
    except OSError:
        addrs = set()
    # Also ask the kernel which source IP routes out (hotspot LAN).
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.connect(("8.8.8.8", 53))
        addrs.add(s.getsockname()[0])
        s.close()
    except OSError:
        pass
    for a in addrs:
        ip = ipaddress.ip_address(a)
        if ip.is_private and ip not in ipaddress.ip_network("100.64.0.0/10"):
            nets.add(ipaddress.ip_network(f"{a}/24", strict=False))
    return nets


def _probe(ip):
    url = f"http://{ip}:8765/health"
    try:
        with urllib.request.urlopen(url, timeout=0.5) as resp:
            data = json.loads(resp.read())
        if data.get("service") == "kindle-agent-face":
            return f"http://{ip}:8765"
    except Exception:
        pass
    return None


def discover_kindle():
    """Scan local subnets for the Kindle; update + persist KINDLE."""
    global KINDLE
    candidates = []
    for net in _local_subnets():
        candidates.extend(str(h) for h in net.hosts())
    found = None
    with concurrent.futures.ThreadPoolExecutor(max_workers=64) as pool:
        futures = [pool.submit(_probe, ip) for ip in candidates]
        for fut in concurrent.futures.as_completed(futures):
            if fut.result():
                found = fut.result()
                break
        for fut in futures:
            fut.cancel()
    if not found:
        return None
    with _lock:
        if found != KINDLE:
            print(f"kindle rediscovered: {KINDLE} -> {found}")
            KINDLE = found
            _persist_env(found)
    return found


def _persist_env(url):
    try:
        if not os.path.exists(ENV_FILE):
            return
        lines = open(ENV_FILE).read().splitlines()
        lines = [f"KINDLE_FACE_URL={url}" if l.startswith("KINDLE_FACE_URL=") else l
                 for l in lines]
        tmp = ENV_FILE + ".tmp"
        with open(tmp, "w") as f:
            f.write("\n".join(lines) + "\n")
        os.chmod(tmp, 0o600)
        os.replace(tmp, ENV_FILE)
    except OSError as e:
        print(f"could not persist {ENV_FILE}: {e}")


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):  # keep logs one-line
        print("%s %s" % (self.address_string(), fmt % args))

    def _reply(self, code, body, ctype="application/json"):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _try_forward(self, data):
        req = urllib.request.Request(
            KINDLE + self.path, data=data, method=self.command,
            headers={"Content-Type": self.headers.get("Content-Type", "application/json"),
                     "Authorization": f"Bearer {KINDLE_TOKEN}"})
        with urllib.request.urlopen(req, timeout=6) as resp:
            return resp.status, resp.read(), resp.headers.get("Content-Type", "application/json")

    def _forward(self):
        if self.path not in ALLOWED:
            return self._reply(404, b'{"ok":false,"error":"not forwarded"}')
        if RELAY_TOKEN and self.headers.get("Authorization") != f"Bearer {RELAY_TOKEN}":
            return self._reply(401, b'{"ok":false,"error":"bad relay token"}')
        length = int(self.headers.get("Content-Length") or 0)
        data = self.rfile.read(length) if length else None
        try:
            code, body, ctype = self._try_forward(data)
            return self._reply(code, body, ctype)
        except urllib.error.HTTPError as e:
            return self._reply(e.code, e.read())
        except Exception as e:  # Kindle IP changed / asleep / offline
            if AUTODISCOVER and discover_kindle():
                try:
                    code, body, ctype = self._try_forward(data)
                    return self._reply(code, body, ctype)
                except urllib.error.HTTPError as e2:
                    return self._reply(e2.code, e2.read())
                except Exception as e2:
                    e = e2
            self._reply(502, json.dumps({"ok": False, "error": f"kindle unreachable: {e}"}).encode())

    do_GET = _forward
    do_POST = _forward


if __name__ == "__main__":
    if not KINDLE or not RELAY_TOKEN:
        raise SystemExit("Set KINDLE_FACE_URL, KINDLE_FACE_TOKEN and RELAY_TOKEN first.")
    print(f"relay :{PORT} -> {KINDLE} (paths: {', '.join(sorted(ALLOWED))}, "
          f"autodiscover={'on' if AUTODISCOVER else 'off'})")
    ThreadingHTTPServer(("", PORT), Handler).serve_forever()
