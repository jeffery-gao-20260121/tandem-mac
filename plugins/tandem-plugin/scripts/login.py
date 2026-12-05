#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# dependencies = [
#   "keyring>=25.7,<26",
# ]
# ///
import argparse
import base64
import hashlib
import html
import http.server
import json
import os
import secrets
import sys
import time
import urllib.parse
import webbrowser
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import background, config, progress, sender

GRANT = "urn:ietf:params:oauth:grant-type:device_code"
BUDGET = 90
SLOWDOWN = 5
LIFETIME = 600
STARTUP = 5
TICK = 1
RETRY = 86400
ERRORS = {
    "access_denied": "The sign-in was denied on the Tandem website. Run /tandem-login again if that was a mistake.",
    "expired_token": "The sign-in expired after 10 minutes. Run /tandem-login again.",
    "invalid_grant": "The sign-in request is no longer valid. Run /tandem-login again.",
    "rate_limited": "Too many attempts. Try again in a few minutes.",
    "credentials": "The token cannot be saved in the credential manager of this computer. Run /tandem-login from a desktop session of your own account.",
}
PAGE = "<!doctype html><meta charset=utf-8><title>Tandem</title><body style=\"font-family:sans-serif;margin:3rem\"><p>{}</p></body>"


def reply(value: dict) -> int:
    print(json.dumps(value))
    return 0 if value.get("ok", True) else 1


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


def failure(status: int, body: dict, request_id: str) -> dict:
    error = body.get("error")
    code = error if isinstance(error, str) else (error or {}).get("code", "")
    fallback = "Cannot reach Tandem. Check the network and try again." if status == 0 else f"Signing in failed with HTTP {status}. Try again later."
    return {"ok": False, "error": ERRORS.get(code, fallback), "request": request_id}


def finish(status: int, body: dict, request_id: str) -> dict:
    if status != 200:
        return failure(status, body, request_id)
    try:
        config.store(body["access_token"])
    except Exception:
        return {"ok": False, "error": ERRORS["credentials"], "request": request_id}
    status, remote, _ = sender.request("GET", "/v1/config", token=body["access_token"], timeout=10)
    if status == 200:
        config.remember(remote)
    return {"ok": True, "email": body["email"]}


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


def callback(port: int) -> str:
    return f"http://127.0.0.1:{port}/callback"


def browser(portal: str) -> int | None:
    attempt = {"mode": "browser", "gateway": config.GATEWAY, "state": secrets.token_urlsafe(24), "verifier": secrets.token_urlsafe(48), "started": time.time(), "expires": time.time() + LIFETIME}
    save(attempt)
    if not background.spawn([sys.executable, str(Path(__file__).resolve()), "listen"], {"state": attempt["state"]}):
        return None
    deadline = time.monotonic() + STARTUP
    while not (redirect := load().get("redirect_uri")):
        if time.monotonic() >= deadline:
            return None
        time.sleep(0.1)
    query = {"response_type": "code", "client_id": config.PLUGIN, "redirect_uri": redirect, "code_challenge": challenge(attempt["verifier"]), "code_challenge_method": "S256", "state": attempt["state"]}
    address = f"{portal}/authorize?{urllib.parse.urlencode(query)}"
    return reply({"mode": "browser", "url": address, "opened": webbrowser.open(address), "expires_in": LIFETIME})


def device(portal: str) -> int:
    status, body, request_id = sender.request("POST", "/v1/device", form={"client_id": config.PLUGIN}, timeout=10)
    if status != 200:
        return reply(failure(status, body, request_id))
    save({"mode": "device", "gateway": config.GATEWAY, "device_code": body["device_code"], "interval": body["interval"], "started": time.time(), "expires": time.time() + body["expires_in"]})
    page = f"{portal}/device"
    return reply({"mode": "device", "verification_uri": page, "verification_uri_complete": f"{page}?{urllib.parse.urlencode({'user_code': body['user_code']})}", "user_code": body["user_code"], "expires_in": body["expires_in"]})


def start(portal: str, browse: bool) -> int:
    if browse and graphical():
        shown = browser(portal)
        if shown is not None:
            return shown
    return device(portal)


def automatic(portal: str) -> int:
    with progress.locked("login", 0) as free:
        if not free:
            return 0
        token, last = config.token(), load()
        recent = time.time() < last.get("started", 0) + RETRY and not last.get("result", {}).get("ok")
        if (token and not sender.halted(token)) or recent or not graphical():
            return 0
        browser(portal)
    return 0


def redeem(values: dict, redirect: str, verifier: str) -> dict:
    if values.get("error"):
        return failure(400, {"error": values["error"]}, "")
    form = {"grant_type": "authorization_code", "code": values["code"], "redirect_uri": redirect, "code_verifier": verifier, "client_id": config.PLUGIN}
    return finish(*sender.request("POST", "/v1/token", form=form, timeout=10))


def listen() -> int:
    wanted = json.loads(sys.stdin.read() or "{}").get("state")
    attempt = load()
    if not wanted or attempt.get("state") != wanted:
        return 0
    config.GATEWAY = attempt["gateway"]
    result: dict = {}

    class Callback(http.server.BaseHTTPRequestHandler):
        def do_GET(self) -> None:
            target = urllib.parse.urlsplit(self.path)
            values = dict(urllib.parse.parse_qsl(target.query))
            if result or target.path != "/callback" or values.get("state") != wanted or not (values.get("code") or values.get("error")):
                self.send_error(404)
                return
            result.update(redeem(values, callback(self.server.server_port), attempt["verifier"]))
            message = f"Tandem is connected for {html.escape(result['email'])}. You can close this tab." if result["ok"] else f"Signing in to Tandem failed: {html.escape(result['error'])}"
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
        save({**current, "redirect_uri": callback(server.server_port)})
        server.timeout = TICK
        while not result and time.time() < attempt["expires"] and load().get("state") == wanted:
            server.handle_request()
    current = load()
    if result and current.get("state") == wanted:
        save({**current, "result": result})
    return 0


def poll(pending: dict, deadline: float) -> dict | None:
    while True:
        if time.monotonic() + pending["interval"] > deadline:
            save(pending)
            return None
        time.sleep(pending["interval"])
        status, body, request_id = sender.request("POST", "/v1/token", form={"grant_type": GRANT, "device_code": pending["device_code"], "client_id": config.PLUGIN}, timeout=10)
        code = body.get("error") if isinstance(body.get("error"), str) else ""
        if code == "slow_down":
            pending["interval"] += SLOWDOWN
        if status == 200 or code not in ("", "authorization_pending", "slow_down"):
            return finish(status, body, request_id)


def settle(pending: dict, deadline: float) -> dict | None:
    while "result" not in pending:
        if time.monotonic() + TICK > deadline or time.time() >= pending["expires"]:
            return None
        time.sleep(TICK)
        pending = load() or pending
    return pending["result"]


def wait() -> int:
    pending = load()
    if pending.get("mode") not in ("browser", "device"):
        return reply({"ok": False, "error": "No sign-in is in progress. Run /tandem-login again."})
    config.GATEWAY = pending["gateway"]
    result = (settle if pending["mode"] == "browser" else poll)(pending, time.monotonic() + BUDGET)
    if result is None:
        if time.time() < pending["expires"]:
            return reply({"pending": True})
        result = {"ok": False, "error": ERRORS["expired_token"]}
    state().unlink(missing_ok=True)
    return reply(result)


def main() -> int:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("step", choices=("start", "wait", "listen"))
    parser.add_argument("--code", action="store_true")
    parser.add_argument("--automatic", action="store_true")
    parser.add_argument("--url", default="")
    parser.add_argument("--portal", default="")
    arguments = parser.parse_args()
    if arguments.step == "listen":
        return listen()
    if arguments.step == "wait":
        return wait()
    config.GATEWAY = config.gateway(arguments.url or config.option("TANDEM_URL"))
    portal = config.gateway(arguments.portal or config.option("TANDEM_LOGIN_URL") or config.GATEWAY)
    if arguments.automatic:
        return automatic(portal)
    return start(portal, not arguments.code)


if __name__ == "__main__":
    sys.exit(main())
