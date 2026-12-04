import io
import json
import subprocess
from types import SimpleNamespace
from datetime import date, datetime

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
    calls = SimpleNamespace(installs=[], entries=[{"id": "tandem-plugin@mspbots", "scope": "user"}], inputs={"TANDEM_URL": "http://localhost:3300"}, requests=[], replies=[], sleeps=[])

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

    monkeypatch.setattr(login.shutil, "which", lambda name: "claude")
    monkeypatch.setattr(login.subprocess, "run", run)
    monkeypatch.setattr(login.sender, "request", request)
    monkeypatch.setattr(login.time, "sleep", calls.sleeps.append)
    return calls


def device(expires_in=600):
    return 200, {"device_code": "device-1", "user_code": "WDJB-MJHT", "verification_uri": "http://localhost:3300/device", "verification_uri_complete": "http://localhost:3300/device?user_code=WDJB-MJHT", "expires_in": expires_in, "interval": 5}, "request-1"


def refused(code):
    return 400, {"error": code, "error_description": code}, "request-2"


def test_login_start_saves_the_device_code(data, cli, monkeypatch, capsys):
    cli.replies = [device()]
    monkeypatch.setattr("sys.argv", ["login.py", "start"])
    assert login.main() == 0
    assert json.loads(capsys.readouterr().out) == {"verification_uri": "http://localhost:3300/device", "verification_uri_complete": "http://localhost:3300/device?user_code=WDJB-MJHT", "user_code": "WDJB-MJHT", "expires_in": 600}
    assert cli.requests == [("POST", "http://localhost:3300/v1/device", {"client_id": "tandem-plugin"}, "")]
    assert json.loads((data / "device.json").read_text(encoding="utf-8"))["device_code"] == "device-1"


def test_login_wait_writes_the_config_in_the_installed_scope(data, cli, monkeypatch, capsys):
    cli.entries = [{"id": "tandem-plugin@mspbots", "scope": "user"}, {"id": "tandem-plugin@mspbots", "scope": "local"}]
    cli.replies = [device(), refused("authorization_pending"), refused("slow_down"), (200, {"access_token": "tdm_token", "token_type": "Bearer", "email": "user@example.com"}, "request-3"), (200, {"content_upload": True}, "request-4")]
    monkeypatch.setattr("sys.argv", ["login.py", "start"])
    login.main()
    monkeypatch.setattr("sys.argv", ["login.py", "wait"])
    assert login.main() == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"ok": True, "email": "user@example.com"}
    assert cli.sleeps == [5, 5, 10]
    assert cli.requests[1][2] == {"grant_type": login.GRANT, "device_code": "device-1", "client_id": "tandem-plugin"}
    assert cli.requests[-1] == ("GET", "http://localhost:3300/v1/config", None, "tdm_token")
    assert cli.installs == [["plugin", "install", "tandem-plugin@mspbots", "--scope", "local", "--config", "TANDEM_TOKEN=tdm_token", "--config", "TANDEM_EMAIL=user@example.com", "--config", "TANDEM_URL=http://localhost:3300"]]
    assert json.loads((data / "config.json").read_text(encoding="utf-8"))["content_upload"] is True
    assert not (data / "device.json").exists()


def test_login_wait_returns_while_still_pending(data, cli, monkeypatch, capsys):
    cli.replies = [device()] + [refused("authorization_pending")] * 17
    monkeypatch.setattr("sys.argv", ["login.py", "start"])
    login.main()
    clock = iter(range(0, 1000, 5))
    monkeypatch.setattr(login.time, "monotonic", lambda: next(clock))
    monkeypatch.setattr("sys.argv", ["login.py", "wait"])
    assert login.main() == 0
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"pending": True}
    assert len(cli.sleeps) * 5 <= login.BUDGET
    assert (data / "device.json").exists()
    assert cli.installs == []


@pytest.mark.parametrize("code", ["access_denied", "expired_token", "invalid_grant"])
def test_login_wait_stops_when_refused(data, cli, monkeypatch, capsys, code):
    cli.replies = [device(), refused(code)]
    monkeypatch.setattr("sys.argv", ["login.py", "start"])
    login.main()
    monkeypatch.setattr("sys.argv", ["login.py", "wait"])
    assert login.main() == 1
    assert json.loads(capsys.readouterr().out.splitlines()[-1]) == {"ok": False, "error": login.ERRORS[code], "request": "request-2"}
    assert not (data / "device.json").exists()


def test_login_asks_for_the_scope_when_it_cannot_tell(data, cli, monkeypatch, capsys):
    cli.entries = []
    monkeypatch.setattr("sys.argv", ["login.py", "start"])
    assert login.main() == 1
    assert "--scope" in json.loads(capsys.readouterr().out)["error"]
    cli.replies = [device(), (200, {"access_token": "tdm_token", "token_type": "Bearer", "email": "user@example.com"}, "request-3"), (200, {}, "request-4")]
    monkeypatch.setattr("sys.argv", ["login.py", "start", "--scope", "project"])
    assert login.main() == 0
    monkeypatch.setattr("sys.argv", ["login.py", "wait", "--scope", "project"])
    assert login.main() == 0
    assert cli.installs[0][:5] == ["plugin", "install", "tandem-plugin@mspbots", "--scope", "project"]
