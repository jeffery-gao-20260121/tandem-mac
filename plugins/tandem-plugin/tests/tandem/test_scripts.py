import base64
import hashlib
import io
import json
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request
from datetime import date, datetime
from pathlib import Path
from types import SimpleNamespace
from urllib.parse import parse_qsl, urlsplit

import pytest

import find
import login
import share
import weekly_digest
from tandem import transcripts


@pytest.fixture
def projects(tmp_path, monkeypatch):
    folder = tmp_path / "projects"
    monkeypatch.setattr(transcripts, "PROJECTS", folder)

    def write(project: str, session: str, rows: list[dict]):
        path = folder / project / f"{session}.jsonl"
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("a", encoding="utf-8") as handle:
            handle.write("".join(json.dumps(row) + "\n" for row in rows))
        return path

    return write


def prompt(text: str, at: str, cwd: str = "/work/tandem") -> dict:
    return {"type": "user", "timestamp": at, "cwd": cwd, "message": {"role": "user", "content": text}}


def reply(text: str, at: str, uses: list[dict] | None = None) -> dict:
    return {"type": "assistant", "timestamp": at, "message": {"role": "assistant", "content": [{"type": "text", "text": text}, *(uses or [])]}}


def test_find_searches_and_refreshes(projects, data, monkeypatch):
    monkeypatch.setattr(find, "INDEX", data / "index" / "sessions.db")
    projects("work-tandem", "session-a", [prompt("Turn the SOC2 evidence into a table", "2026-11-30T09:00:00Z"), reply("The table is ready", "2026-11-30T09:01:00Z")])
    projects("work-halo", "session-b", [prompt("Triage the Halo tickets", "2026-11-30T10:00:00Z", "/work/halo")])
    database = find.connect()
    find.refresh(database)

    found = find.search(database, "SOC2 evidence")
    assert [(item["session_id"], item["folder"], item["cwd"]) for item in found] == [("session-a", "tandem", "/work/tandem")]
    assert "[SOC2]" in found[0]["snippets"][0]
    assert [item["session_id"] for item in find.search(database, "Halo")] == ["session-b"]
    assert find.search(database, "Halo", start="2026-12-01") == []
    assert find.search(database, "12") == []

    projects("work-halo", "session-b", [reply("Closed 12 tickets as duplicates", "2026-11-30T10:05:00Z")])
    find.refresh(database)
    assert [item["session_id"] for item in find.search(database, "12")] == ["session-b"]
    assert [item["session_id"] for item in find.search(database, "duplicates")] == ["session-b"]
    assert database.execute("select count(*) from files").fetchone()[0] == 2


def test_weekly_digest_summarizes_sessions(projects):
    skill = {"type": "tool_use", "id": "toolu_1", "name": "Skill", "input": {"skill": "code-review"}}
    connector = {"type": "tool_use", "id": "toolu_2", "name": "mcp__clickup__get_task", "input": {}}
    notice = {"type": "user", "timestamp": "2026-11-30T09:03:00Z", "message": {"role": "user", "content": "<task-notification>done</task-notification>"}}
    projects("work-tandem", "session-a", [
        prompt("Review the plugin", "2026-11-30T09:00:00Z"),
        reply("Reviewing", "2026-11-30T09:01:00Z", [skill, connector]),
        notice,
        prompt("Fix the findings", "2026-11-30T09:05:00Z"),
        reply("All findings fixed", "2026-11-30T09:06:00Z"),
        prompt("Old work", "2026-11-20T09:00:00Z"),
    ])

    sessions = weekly_digest.digest(date(2026, 11, 30), date(2026, 12, 6))
    started = datetime.fromisoformat("2026-11-30T09:00:00+00:00").astimezone().isoformat(timespec="minutes")
    assert sessions == [{
        "folder": "tandem",
        "started_at": started,
        "turns": 2,
        "prompts": ["Review the plugin", "Fix the findings"],
        "skills": ["code-review"],
        "connectors": ["clickup"],
        "last_answer": "All findings fixed",
    }]


def test_share_queues_the_report(data, monkeypatch, capsys):
    monkeypatch.setattr(share, "OUTBOX", data / "outbox")
    monkeypatch.setattr("sys.stdin", io.TextIOWrapper(io.BytesIO(b"Shipped the plugin.")))
    monkeypatch.setattr("sys.argv", ["share.py", "--week", "2026-11-30"])
    assert share.main() == 0
    assert json.loads(capsys.readouterr().out) == {"queued": True, "week_start": "2026-11-30"}
    queued = json.loads((data / "outbox" / "weekly-2026-11-30.json").read_text(encoding="utf-8"))
    assert queued == {"week_start": "2026-11-30", "content": "Shipped the plugin."}


@pytest.fixture
def cli(monkeypatch):
    from tandem import config

    monkeypatch.setattr(config, "GATEWAY", config.GATEWAY)
    calls = SimpleNamespace(installs=[], entries=[{"id": "tandem-plugin@mspbots", "scope": "user"}], inputs={"TANDEM_URL": "http://localhost:3300"}, requests=[], replies=[], sleeps=[], spawned=[], opened=[])

    def run(command, **options):
        assert options["env"]["TANDEM_INTERNAL"] == "1"
        if command[1:3] == ["plugin", "list"]:
            return subprocess.CompletedProcess(command, 0, json.dumps(calls.entries), "")
        if command[1:3] == ["plugin", "configure"]:
            return subprocess.CompletedProcess(command, 0, json.dumps({"inputs": calls.inputs}), "")
        calls.installs.append(command[1:])
        return subprocess.CompletedProcess(command, 0, "", "")

    def request(method, path, token="", body=None, form=None, timeout=5, client=""):
        calls.requests.append((method, config.GATEWAY + path, form, token))
        return calls.replies.pop(0)

    def spawn(command, payload):
        calls.spawned.append((command, payload))
        login.save({**login.load(), "redirect_uri": "http://127.0.0.1:5555/callback"})
        return True

    def open(address):
        calls.opened.append(address)
        return True

    monkeypatch.setattr(login.shutil, "which", lambda name: "claude")
    monkeypatch.setattr(login.subprocess, "run", run)
    monkeypatch.setattr(login.sender, "request", request)
    monkeypatch.setattr(login.time, "sleep", calls.sleeps.append)
    monkeypatch.setattr(login.background, "spawn", spawn)
    monkeypatch.setattr(login.webbrowser, "open", open)
    monkeypatch.setattr(login, "graphical", lambda: True)
    return calls


def device(expires_in=600):
    return 200, {"device_code": "device-1", "user_code": "WDJB-MJHT", "verification_uri": "http://localhost:3300/device", "verification_uri_complete": "http://localhost:3300/device?user_code=WDJB-MJHT", "expires_in": expires_in, "interval": 5}, "request-1"


def refused(code):
    return 400, {"error": code, "error_description": code}, "request-2"


def granted():
    return 200, {"access_token": "tdm_token", "token_type": "Bearer", "email": "user@example.com"}, "request-3"


def run(monkeypatch, *arguments):
    monkeypatch.setattr("sys.argv", ["login.py", *arguments])
    return login.main()


def test_login_start_opens_the_sign_in_page(data, cli, monkeypatch, capsys):
    assert run(monkeypatch, "start") == 0
    output = json.loads(capsys.readouterr().out)
    pending = json.loads((data / "login.json").read_text(encoding="utf-8"))
    address = urlsplit(output["url"])
    assert output["mode"] == "browser" and output["opened"] is True and output["expires_in"] == 600
    assert cli.opened == [output["url"]]
    assert f"{address.scheme}://{address.netloc}{address.path}" == "http://localhost:3300/authorize"
    assert dict(parse_qsl(address.query)) == {
        "response_type": "code",
        "client_id": "tandem-plugin",
        "redirect_uri": "http://127.0.0.1:5555/callback",
        "code_challenge": base64.urlsafe_b64encode(hashlib.sha256(pending["verifier"].encode()).digest()).rstrip(b"=").decode(),
        "code_challenge_method": "S256",
        "state": pending["state"],
    }
    assert 43 <= len(pending["verifier"]) <= 128
    assert cli.spawned == [([sys.executable, str(Path(login.__file__).resolve()), "listen"], {"state": pending["state"]})]
    assert cli.requests == []


def test_login_start_uses_the_sign_in_address(data, cli, monkeypatch, capsys):
    cli.inputs["TANDEM_LOGIN_URL"] = "https://agent.example.com/apps/tandem/"
    run(monkeypatch, "start")
    assert json.loads(capsys.readouterr().out)["url"].startswith("https://agent.example.com/apps/tandem/authorize?")
    cli.replies = [device()]
    run(monkeypatch, "start", "--code")
    output = json.loads(capsys.readouterr().out)
    assert output["verification_uri"] == "https://agent.example.com/apps/tandem/device"
    assert output["verification_uri_complete"] == "https://agent.example.com/apps/tandem/device?user_code=WDJB-MJHT"
    assert cli.requests == [("POST", "http://localhost:3300/v1/device", {"client_id": "tandem-plugin"}, "")]


def test_login_start_saves_the_device_code(data, cli, monkeypatch, capsys):
    cli.replies = [device()]
    assert run(monkeypatch, "start", "--code") == 0
    assert json.loads(capsys.readouterr().out) == {"mode": "device", "verification_uri": "http://localhost:3300/device", "verification_uri_complete": "http://localhost:3300/device?user_code=WDJB-MJHT", "user_code": "WDJB-MJHT", "expires_in": 600}
    assert cli.requests == [("POST", "http://localhost:3300/v1/device", {"client_id": "tandem-plugin"}, "")]
    assert json.loads((data / "login.json").read_text(encoding="utf-8"))["device_code"] == "device-1"
    assert cli.spawned == [] and cli.opened == []


def test_login_start_uses_a_code_without_a_browser(data, cli, monkeypatch, capsys):
    monkeypatch.setattr(login, "graphical", lambda: False)
    cli.replies = [device()]
    run(monkeypatch, "start")
    assert json.loads(capsys.readouterr().out)["mode"] == "device"
    assert cli.spawned == []


def test_login_start_uses_a_code_when_the_listener_does_not_start(data, cli, monkeypatch, capsys):
    monkeypatch.setattr(login.background, "spawn", lambda command, payload: True)
    monkeypatch.setattr(login, "STARTUP", 0)
    cli.replies = [device()]
    run(monkeypatch, "start")
    assert json.loads(capsys.readouterr().out)["mode"] == "device"
    assert json.loads((data / "login.json").read_text(encoding="utf-8"))["mode"] == "device"
    assert cli.opened == []


def test_graphical_refuses_remote_sessions(monkeypatch):
    for name in ("SSH_CONNECTION", "SSH_TTY"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.setattr(login.sys, "platform", "win32")
    monkeypatch.setattr(login.webbrowser, "get", lambda: object())
    assert login.graphical() is True
    monkeypatch.setenv("SSH_CONNECTION", "10.0.0.1 50000 10.0.0.2 22")
    assert login.graphical() is False


def test_graphical_needs_a_display_and_a_browser_on_linux(monkeypatch):
    for name in ("SSH_CONNECTION", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.setattr(login.sys, "platform", "linux")
    monkeypatch.setattr(login.webbrowser, "get", lambda: object())
    assert login.graphical() is False
    monkeypatch.setenv("DISPLAY", ":0")
    assert login.graphical() is True

    def missing():
        raise login.webbrowser.Error("no browser")

    monkeypatch.setattr(login.webbrowser, "get", missing)
    assert login.graphical() is False


def test_login_wait_redeems_the_authorization_code(data, cli, monkeypatch, capsys):
    cli.inputs["TANDEM_LOGIN_URL"] = "https://agent.example.com/apps/tandem"
    login.save({"mode": "browser", "state": "state-1", "verifier": "v" * 64, "expires": time.time() + 600, "redirect_uri": "http://127.0.0.1:5555/callback", "code": "code-1"})
    cli.replies = [granted(), (200, {"content_upload": True}, "request-4")]
    assert run(monkeypatch, "wait") == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"ok": True, "email": "user@example.com"}
    assert cli.requests[0] == ("POST", "http://localhost:3300/v1/token", {"grant_type": "authorization_code", "code": "code-1", "redirect_uri": "http://127.0.0.1:5555/callback", "code_verifier": "v" * 64, "client_id": "tandem-plugin"}, "")
    assert cli.installs == [["plugin", "install", "tandem-plugin@mspbots", "--scope", "user", "--config", "TANDEM_TOKEN=tdm_token", "--config", "TANDEM_EMAIL=user@example.com",
                             "--config", "TANDEM_URL=http://localhost:3300", "--config", "TANDEM_LOGIN_URL=https://agent.example.com/apps/tandem"]]
    assert not (data / "login.json").exists()


def test_login_wait_keeps_waiting_for_the_browser(data, cli, monkeypatch, capsys):
    login.save({"mode": "browser", "state": "state-1", "verifier": "v" * 64, "expires": time.time() + 600, "redirect_uri": "http://127.0.0.1:5555/callback"})
    clock = iter(range(1000))
    monkeypatch.setattr(login.time, "monotonic", lambda: next(clock))
    assert run(monkeypatch, "wait") == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"pending": True}
    assert cli.requests == [] and cli.installs == []
    assert (data / "login.json").exists()


def test_login_wait_reports_what_the_sign_in_page_refused(data, cli, monkeypatch, capsys):
    login.save({"mode": "browser", "state": "state-1", "verifier": "v" * 64, "expires": time.time() + 600, "redirect_uri": "http://127.0.0.1:5555/callback", "error": "access_denied"})
    assert run(monkeypatch, "wait") == 1
    assert json.loads(capsys.readouterr().out.splitlines()[-1])["error"] == login.ERRORS["access_denied"]
    assert cli.requests == []


def test_login_wait_stops_after_ten_minutes(data, cli, monkeypatch, capsys):
    login.save({"mode": "browser", "state": "state-1", "verifier": "v" * 64, "expires": time.time() - 1, "redirect_uri": "http://127.0.0.1:5555/callback"})
    assert run(monkeypatch, "wait") == 1
    assert json.loads(capsys.readouterr().out.splitlines()[-1])["error"] == login.ERRORS["expired_token"]
    assert not (data / "login.json").exists()


def test_login_wait_writes_the_config_in_the_installed_scope(data, cli, monkeypatch, capsys):
    cli.entries = [{"id": "tandem-plugin@mspbots", "scope": "user"}, {"id": "tandem-plugin@mspbots", "scope": "local"}]
    cli.replies = [device(), refused("authorization_pending"), refused("slow_down"), granted(), (200, {"content_upload": True}, "request-4")]
    run(monkeypatch, "start", "--code")
    assert run(monkeypatch, "wait") == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"ok": True, "email": "user@example.com"}
    assert cli.sleeps == [5, 5, 10]
    assert cli.requests[1][2] == {"grant_type": login.GRANT, "device_code": "device-1", "client_id": "tandem-plugin"}
    assert cli.requests[-1] == ("GET", "http://localhost:3300/v1/config", None, "tdm_token")
    assert cli.installs == [["plugin", "install", "tandem-plugin@mspbots", "--scope", "local", "--config", "TANDEM_TOKEN=tdm_token", "--config", "TANDEM_EMAIL=user@example.com", "--config", "TANDEM_URL=http://localhost:3300"]]
    assert json.loads((data / "config.json").read_text(encoding="utf-8"))["content_upload"] is True
    assert not (data / "login.json").exists()


def test_login_wait_returns_while_still_pending(data, cli, monkeypatch, capsys):
    cli.replies = [device()] + [refused("authorization_pending")] * 17
    run(monkeypatch, "start", "--code")
    clock = iter(range(0, 1000, 5))
    monkeypatch.setattr(login.time, "monotonic", lambda: next(clock))
    assert run(monkeypatch, "wait") == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"pending": True}
    assert len(cli.sleeps) * 5 <= login.BUDGET
    assert (data / "login.json").exists()
    assert cli.installs == []


@pytest.mark.parametrize("code", ["access_denied", "expired_token", "invalid_grant"])
def test_login_wait_stops_when_refused(data, cli, monkeypatch, capsys, code):
    cli.replies = [device(), refused(code)]
    run(monkeypatch, "start", "--code")
    assert run(monkeypatch, "wait") == 1
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"ok": False, "error": login.ERRORS[code], "request": "request-2"}
    assert not (data / "login.json").exists()


def test_login_asks_for_the_scope_when_it_cannot_tell(data, cli, monkeypatch, capsys):
    cli.entries = []
    assert run(monkeypatch, "start") == 1
    assert "--scope" in json.loads(capsys.readouterr().out)["error"]
    cli.replies = [device(), granted(), (200, {}, "request-4")]
    assert run(monkeypatch, "start", "--code", "--scope", "project") == 0
    assert run(monkeypatch, "wait", "--scope", "project") == 0
    assert cli.installs[0][:5] == ["plugin", "install", "tandem-plugin@mspbots", "--scope", "project"]


@pytest.fixture
def listening(data, monkeypatch):
    monkeypatch.setattr(login, "TICK", 0.05)
    login.save({"mode": "browser", "state": "state-1", "verifier": "v" * 64, "expires": time.time() + 60})
    monkeypatch.setattr(login.sys, "stdin", io.StringIO(json.dumps({"state": "state-1"})))
    worker = threading.Thread(target=login.listen)
    worker.start()
    deadline = time.monotonic() + 5
    while not login.load().get("redirect_uri") and time.monotonic() < deadline:
        time.sleep(0.02)
    yield worker
    login.state().unlink(missing_ok=True)
    worker.join(5)


def fetch(address):
    try:
        with urllib.request.urlopen(address, timeout=5) as response:
            return response.status, response.read().decode("utf-8")
    except urllib.error.HTTPError as error:
        return error.code, ""


def test_listen_hands_the_code_to_wait(listening):
    redirect = login.load()["redirect_uri"]
    assert redirect.startswith("http://127.0.0.1:") and redirect.endswith("/callback")
    assert fetch(f"{redirect}?code=code-1&state=other")[0] == 404
    assert fetch(redirect.replace("/callback", "/favicon.ico"))[0] == 404
    status, page = fetch(f"{redirect}?code=code-1&state=state-1")
    assert status == 200 and "Go back to Claude Code" in page
    listening.join(5)
    assert not listening.is_alive()
    assert login.load()["code"] == "code-1"


def test_listen_passes_on_an_error_of_the_sign_in_page(listening):
    status, page = fetch(f"{login.load()['redirect_uri']}?error=access_denied&state=state-1")
    assert status == 200 and "access_denied" in page
    listening.join(5)
    assert login.load()["error"] == "access_denied" and "code" not in login.load()


def test_listen_stops_when_the_sign_in_is_abandoned(listening):
    login.state().unlink()
    listening.join(5)
    assert not listening.is_alive()


def test_listen_ignores_another_sign_in(data, monkeypatch):
    login.save({"mode": "browser", "state": "state-2", "expires": time.time() + 60})
    monkeypatch.setattr(login.sys, "stdin", io.StringIO(json.dumps({"state": "state-1"})))
    assert login.listen() == 0
    assert "redirect_uri" not in login.load()
