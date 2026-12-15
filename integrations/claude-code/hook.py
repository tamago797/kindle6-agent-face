#!/usr/bin/env python3
"""Claude Code hook: mirror Claude Code's activity onto the Kindle face.

Wire it in ~/.claude/settings.json (see settings.example.json). Claude
Code passes a JSON event on stdin; this script maps it to a face state
and POSTs it to the Kindle. It always exits 0 and times out fast, so a
sleeping/unreachable Kindle can never slow down or break Claude Code.

Env: KINDLE_FACE_URL, KINDLE_FACE_TOKEN (same as client/kindle_face.py).
"""
import json
import os
import sys
import tempfile
import time
import urllib.request

# event -> (state, message template)
EVENTS = {
    "SessionStart": ("idle", "claude code ready"),
    "UserPromptSubmit": ("thinking", "reading your prompt"),
    "PreToolUse": ("working", "{tool}"),
    "PostToolUse": ("working", "tool finished"),
    "Notification": ("waiting", "needs your input"),
    "Stop": ("done", "turn complete"),
    "SubagentStop": ("working", "subagent finished"),
    "PreCompact": ("thinking", "compacting context"),
    "SessionEnd": ("sleep", "session ended"),
}
THROTTLE_SECONDS = 5  # e-ink is slow; don't repaint for every tool call
STAMP = os.path.join(tempfile.gettempdir(), "kindle-agent-face-hook.stamp")


def main():
    try:
        event = json.load(sys.stdin)
    except Exception:
        return 0
    name = event.get("hook_event_name", "")
    if name not in EVENTS:
        return 0
    state, template = EVENTS[name]
    tool = event.get("tool_name", "working")
    message = template.format(tool=tool)[:60]

    # Throttle the chatty tool events; always let state changes through.
    if name in ("PreToolUse", "PostToolUse"):
        try:
            last = os.path.getmtime(STAMP)
            if time.time() - last < THROTTLE_SECONDS:
                return 0
        except OSError:
            pass
        try:
            open(STAMP, "w").close()
        except OSError:
            pass

    base = os.environ.get("KINDLE_FACE_URL", "").rstrip("/")
    if not base:
        return 0
    body = json.dumps({"agent": "claude-code", "state": state,
                       "message": message}).encode()
    req = urllib.request.Request(
        base + "/face", data=body, method="POST",
        headers={"Content-Type": "application/json",
                 "Authorization": "Bearer " + os.environ.get("KINDLE_FACE_TOKEN", "")})
    try:
        urllib.request.urlopen(req, timeout=1.5).read()
    except Exception:
        pass  # Kindle asleep/offline: never disturb Claude Code.
    return 0


if __name__ == "__main__":
    sys.exit(main())
