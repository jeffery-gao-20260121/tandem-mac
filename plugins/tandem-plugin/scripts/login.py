#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# ///
import argparse
import base64
import hashlib
import html
import http.server
import json
import os
import secrets
import shutil
import subprocess
import sys
import time
import urllib.parse
import webbrowser
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import background, config, sender

PLUGIN = "tandem-plugin"
GRANT = "urn:ietf:params:oauth:grant-type:device_code"
SCOPES = ("local", "project", "user")
BUDGET = 90
SLOWDOWN = 5
LIFETIME = 600
STARTUP = 5
TICK = 1
ERRORS = {
    "access_denied": "The sign-in was denied on the Tandem website. Run /tandem-login again if that was a mistake.",
    "expired_token": "The sign-in expired after 10 minutes. Run /tandem-login again.",
    "invalid_grant": "The sign-in request is no longer valid. Run /tandem-login again.",
    "rate_limited": "Too many attempts. Try again in a few minutes.",
}
PAGE = "<!doctype html><meta charset=utf-8><title>Tandem</title><body style=\"font-family:sans-serif;margin:3rem\"><p>{}</p></body>"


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
    return config.DATA / "login.json"


def load() -> dict:
    try:
        value = json.loads(state().read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}
    return value if isinstance(value, dict) else {}


def save(value: dict) -> None:
    state().parent.mkdir(parents=True, exist_ok=True)
    draft = state().with_suffix(f".{os.getpid()}.tmp")
    draft.write_text(json.dumps(value), encoding="utf-8")
    os.replace(draft, state())


def failure(status: int, body: dict, request_id: str) -> int:
    error = body.get("error")
    code = error if isinstance(error, str) else (error or {}).get("code", "")
    fallback = "Cannot reach Tandem. Check the network and try again." if status == 0 else f"Signing in failed with HTTP {status}. Try again later."
    return reply({"ok": False, "error": ERRORS.get(code, fallback), "request": request_id})


def graphical() -> bool:
    if os.environ.get("SSH_CONNECTION") or os.environ.get("SSH_TTY"):
        return False
    if sys.platform.startswith("linux") and not (os.environ.get("DISPLAY") or os.environ.get("WAYLAND_DISPLAY")):
        return False
    try:
        webbrowser.get()
    except webbrowser.Error:
        return False
    return True


def challenge(verifier: str) -> str:
    return base64.urlsafe_b64encode(hashlib.sha256(verifier.encode("ascii")).digest()).rstrip(b"=").decode("ascii")


def browser(portal: str) -> int | None:
    attempt = {"mode": "browser", "state": secrets.token_urlsafe(24), "verifier": secrets.token_urlsafe(48), "expires": time.time() + LIFETIME}
    save(attempt)
    if not background.spawn([sys.executable, str(Path(__file__).resolve()), "listen"], {"state": attempt["state"]}):
        return None
    deadline = time.monotonic() + STARTUP
    while not (redirect := load().get("redirect_uri")):
        if time.monotonic() >= deadline:
            return None
        time.sleep(0.1)
    query = {"response_type": "code", "client_id": PLUGIN, "redirect_uri": redirect, "code_challenge": challenge(attempt["verifier"]), "code_challenge_method": "S256", "state": attempt["state"]}
    address = f"{portal}/authorize?{urllib.parse.urlencode(query)}"
    return reply({"mode": "browser", "url": address, "opened": webbrowser.open(address), "expires_in": LIFETIME})


def device(portal: str) -> int:
    status, body, request_id = sender.request("POST", "/v1/device", form={"client_id": PLUGIN}, timeout=10)
    if status != 200:
        return failure(status, body, request_id)
    save({"mode": "device", "device_code": body["device_code"], "interval": body["interval"], "expires": time.time() + body["expires_in"]})
    page = f"{portal}/device"
    return reply({"mode": "device", "verification_uri": page, "verification_uri_complete": f"{page}?{urllib.parse.urlencode({'user_code': body['user_code']})}", "user_code": body["user_code"], "expires_in": body["expires_in"]})


def start(portal: str, browse: bool) -> int:
    if browse and graphical():
        shown = browser(portal)
        if shown is not None:
            return shown
    return device(portal)


def listen() -> int:
    wanted = json.loads(sys.stdin.read() or "{}").get("state")
    attempt = load()
    if not wanted or attempt.get("state") != wanted:
        return 0
    arrived: dict = {}

    class Callback(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:
            target = urllib.parse.urlsplit(self.path)
            values = dict(urllib.parse.parse_qsl(target.query))
            if target.path != "/callback" or values.get("state") != wanted or not (values.get("code") or values.get("error")):
                self.send_error(404)
                return
            arrived.update({key: values[key] for key in ("code", "error") if values.get(key)})
            message = "Tandem received the sign-in. Go back to Claude Code to finish; you can close this tab." if "code" in arrived else f"Signing in to Tandem failed: {html.escape(arrived['error'])}. Go back to Claude Code and run /tandem-login again."
            page = PAGE.format(message).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(page)))
            self.end_headers()
            self.wfile.write(page)

        def log_message(self, *arguments) -> None:
            pass

    try:
        server = http.server.HTTPServer(("127.0.0.1", 0), Callback)
    except OSError:
        return 0
    with server:
        current = load()
        if current.get("state") != wanted:
            return 0
        save({**current, "redirect_uri": f"http://127.0.0.1:{server.server_port}/callback"})
        server.timeout = TICK
        while not arrived and time.time() < attempt["expires"] and load().get("state") == wanted:
            server.handle_request()
    current = load()
    if arrived and current.get("state") == wanted:
        save({**current, **arrived})
    return 0


def poll(pending: dict, deadline: float) -> tuple[int, dict, str] | None:
    while True:
        if time.monotonic() + pending["interval"] > deadline:
            save(pending)
            return None
        time.sleep(pending["interval"])
        status, body, request_id = sender.request("POST", "/v1/token", form={"grant_type": GRANT, "device_code": pending["device_code"], "client_id": PLUGIN}, timeout=10)
        code = body.get("error") if isinstance(body.get("error"), str) else ""
        if code == "slow_down":
            pending["interval"] += SLOWDOWN
        if status == 200 or code not in ("", "authorization_pending", "slow_down"):
            return status, body, request_id


def redeem(pending: dict, deadline: float) -> tuple[int, dict, str] | None:
    while not (pending.get("code") or pending.get("error")):
        if time.monotonic() + TICK > deadline or time.time() >= pending["expires"]:
            return None
        time.sleep(TICK)
        pending = load() or pending
    if pending.get("error"):
        return 400, {"error": pending["error"]}, ""
    form = {"grant_type": "authorization_code", "code": pending["code"], "redirect_uri": pending["redirect_uri"], "code_verifier": pending["verifier"], "client_id": PLUGIN}
    return sender.request("POST", "/v1/token", form=form, timeout=10)


def wait(plugin: str, scope: str, settings: dict) -> int:
    pending = load()
    if pending.get("mode") not in ("browser", "device"):
        return reply({"ok": False, "error": "No sign-in is in progress. Run /tandem-login again."})
    if time.time() >= pending["expires"]:
        state().unlink(missing_ok=True)
        return reply({"ok": False, "error": ERRORS["expired_token"]})
    outcome = (redeem if pending["mode"] == "browser" else poll)(pending, time.monotonic() + BUDGET)
    if outcome is None:
        if time.time() >= pending["expires"]:
            state().unlink(missing_ok=True)
            return reply({"ok": False, "error": ERRORS["expired_token"]})
        return reply({"pending": True})
    state().unlink(missing_ok=True)
    status, body, request_id = outcome
    if status != 200:
        return failure(status, body, request_id)
    token, email = body["access_token"], body["email"]
    values = {"TANDEM_TOKEN": token, "TANDEM_EMAIL": email, **settings}
    result = claude("plugin", "install", plugin, "--scope", scope, *[part for key, value in values.items() for part in ("--config", f"{key}={value}")])
    if result.returncode != 0:
        return reply({"ok": False, "error": f"Saving the plugin config failed with exit code {result.returncode}. Restart Claude Code and run /tandem-login again."})
    status, remote, _ = sender.request("GET", "/v1/config", token=token, timeout=10)
    if status == 200:
        config.remember(remote)
    return reply({"ok": True, "email": email})


def main() -> int:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("step", choices=("start", "wait", "listen"))
    parser.add_argument("--scope", choices=SCOPES)
    parser.add_argument("--code", action="store_true")
    arguments = parser.parse_args()
    if arguments.step == "listen":
        return listen()
    if shutil.which("claude") is None:
        return reply({"ok": False, "error": "The claude command was not found. Make sure Claude Code is installed and on PATH."})
    located = locate(arguments.scope)
    if located is None:
        return reply({"ok": False, "error": "Cannot tell where tandem-plugin is installed. Ask whether it is installed for the user, the project or locally, and run again with --scope user, --scope project or --scope local."})
    plugin, scope = located
    inputs = options(plugin)
    config.GATEWAY = config.gateway(inputs.get("TANDEM_URL", ""))
    portal = config.gateway(inputs.get("TANDEM_LOGIN_URL") or config.GATEWAY)
    if arguments.step == "start":
        return start(portal, not arguments.code)
    return wait(plugin, scope, {"TANDEM_URL": config.GATEWAY, **({"TANDEM_LOGIN_URL": portal} if inputs.get("TANDEM_LOGIN_URL") else {})})


if __name__ == "__main__":
    sys.exit(main())
