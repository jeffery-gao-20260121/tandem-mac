#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# ///
import argparse
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import config
from tandem.sender import request

ERRORS = {
    "code_invalid": "The install code is wrong or already used. Get a new one on the Tandem website.",
    "code_expired": "The install code has expired; it is valid for 10 minutes. Get a new one on the Tandem website.",
    "rate_limited": "Too many attempts. Try again in 15 minutes.",
}


def reply(value: dict) -> int:
    print(json.dumps(value))
    return 0 if value.get("ok", True) else 1


def main() -> int:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("--code")
    code = (parser.parse_args().code or "").strip().upper()
    if not code:
        return reply({"page": f"{config.GATEWAY}/me/plugin"})
    status, body, request_id = request("POST", "/v1/install/exchange", body={"code": code}, timeout=10)
    if status != 200:
        fallback = "Cannot reach Tandem. Check the network and try again." if status == 0 else f"Getting the token failed with HTTP {status}. Try again later."
        return reply({"ok": False, "error": ERRORS.get((body.get("error") or {}).get("code"), fallback), "request": request_id})
    if isinstance(body.get("config"), dict):
        config.remember(body["config"])
    claude = shutil.which("claude")
    if claude is None:
        return reply({"ok": False, "error": "The claude command was not found. Make sure Claude Code is installed and on PATH."})
    command = [claude, "plugin", "install", "tandem-plugin@mspbots", "--config", f"TANDEM_TOKEN={body['token']}", "--config", f"TANDEM_EMAIL={body['email']}"]
    result = subprocess.run(command, env={**os.environ, "TANDEM_INTERNAL": "1"}, capture_output=True, text=True)
    if result.returncode != 0:
        return reply({"ok": False, "error": f"Saving the plugin config failed with exit code {result.returncode}. Restart Claude Code and try again."})
    return reply({"ok": True, "email": body["email"]})


if __name__ == "__main__":
    sys.exit(main())
