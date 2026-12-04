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
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import config, sender

PLUGIN = "tandem-plugin"
GRANT = "urn:ietf:params:oauth:grant-type:device_code"
SCOPES = ("local", "project", "user")
BUDGET = 90
SLOWDOWN = 5
ERRORS = {
    "access_denied": "The sign-in was denied on the Tandem website. Run /tandem-login again if that was a mistake.",
    "expired_token": "The code expired after 10 minutes. Run /tandem-login again.",
    "invalid_grant": "The sign-in request is no longer valid. Run /tandem-login again.",
    "rate_limited": "Too many attempts. Try again in a few minutes.",
}


def reply(value: dict) -> int:
    print(json.dumps(value))
    return 0 if value.get("ok", True) else 1


def claude(*arguments: str) -> subprocess.CompletedProcess:
    return subprocess.run([shutil.which("claude") or "claude", *arguments], env={**os.environ, "TANDEM_INTERNAL": "1"}, capture_output=True, text=True, encoding="utf-8")


def parsed(result: subprocess.CompletedProcess) -> object:
    try:
        return json.loads(result.stdout) if result.returncode == 0 else None
    except ValueError:
        return None


def locate(scope: str | None) -> tuple[str, str] | None:
    entries = parsed(claude("plugin", "list", "--json"))
    installed = [entry for entry in entries if isinstance(entry, dict) and str(entry.get("id", "")).split("@")[0] == PLUGIN] if isinstance(entries, list) else []
    if scope:
        return (installed[0]["id"] if installed else f"{PLUGIN}@mspbots"), scope
    for wanted in SCOPES:
        for entry in installed:
            if entry.get("scope") == wanted:
                return entry["id"], wanted
    return None


def options(plugin: str) -> dict:
    value = parsed(claude("plugin", "configure", plugin, "--json"))
    inputs = value.get("inputs") if isinstance(value, dict) else None
    return inputs if isinstance(inputs, dict) else {}


def state() -> Path:
    return config.DATA / "device.json"


def failure(status: int, body: dict, request_id: str) -> int:
    error = body.get("error")
    code = error if isinstance(error, str) else (error or {}).get("code", "")
    fallback = "Cannot reach Tandem. Check the network and try again." if status == 0 else f"Signing in failed with HTTP {status}. Try again later."
    return reply({"ok": False, "error": ERRORS.get(code, fallback), "request": request_id})


def start() -> int:
    status, body, request_id = sender.request("POST", "/v1/device", form={"client_id": PLUGIN}, timeout=10)
    if status != 200:
        return failure(status, body, request_id)
    state().parent.mkdir(parents=True, exist_ok=True)
    state().write_text(json.dumps({"device_code": body["device_code"], "interval": body["interval"], "expires": time.time() + body["expires_in"]}), encoding="utf-8")
    return reply({key: body[key] for key in ("verification_uri", "verification_uri_complete", "user_code", "expires_in")})


def wait(plugin: str, scope: str) -> int:
    try:
        pending = json.loads(state().read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return reply({"ok": False, "error": "No sign-in is in progress. Run /tandem-login again."})
    deadline = time.monotonic() + BUDGET
    while True:
        if time.time() >= pending["expires"]:
            state().unlink(missing_ok=True)
            return reply({"ok": False, "error": ERRORS["expired_token"]})
        if time.monotonic() + pending["interval"] > deadline:
            state().write_text(json.dumps(pending), encoding="utf-8")
            return reply({"pending": True})
        time.sleep(pending["interval"])
        status, body, request_id = sender.request("POST", "/v1/token", form={"grant_type": GRANT, "device_code": pending["device_code"], "client_id": PLUGIN}, timeout=10)
        if status == 200:
            break
        code = body.get("error") if isinstance(body.get("error"), str) else ""
        if code == "slow_down":
            pending["interval"] += SLOWDOWN
        if code not in ("", "authorization_pending", "slow_down"):
            state().unlink(missing_ok=True)
            return failure(status, body, request_id)
    state().unlink(missing_ok=True)
    token, email = body["access_token"], body["email"]
    result = claude("plugin", "install", plugin, "--scope", scope, "--config", f"TANDEM_TOKEN={token}", "--config", f"TANDEM_EMAIL={email}", "--config", f"TANDEM_URL={config.GATEWAY}")
    if result.returncode != 0:
        return reply({"ok": False, "error": f"Saving the plugin config failed with exit code {result.returncode}. Restart Claude Code and run /tandem-login again."})
    status, settings, _ = sender.request("GET", "/v1/config", token=token, timeout=10)
    if status == 200:
        config.remember(settings)
    return reply({"ok": True, "email": email})


def main() -> int:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("step", choices=("start", "wait"))
    parser.add_argument("--scope", choices=SCOPES)
    arguments = parser.parse_args()
    if shutil.which("claude") is None:
        return reply({"ok": False, "error": "The claude command was not found. Make sure Claude Code is installed and on PATH."})
    located = locate(arguments.scope)
    if located is None:
        return reply({"ok": False, "error": "Cannot tell where tandem-plugin is installed. Ask whether it is installed for the user, the project or locally, and run again with --scope user, --scope project or --scope local."})
    plugin, scope = located
    config.GATEWAY = config.gateway(options(plugin).get("TANDEM_URL", ""))
    return start() if arguments.step == "start" else wait(plugin, scope)


if __name__ == "__main__":
    sys.exit(main())
