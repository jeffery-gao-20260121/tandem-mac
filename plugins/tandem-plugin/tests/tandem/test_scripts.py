import io
import json
import subprocess
from datetime import date, datetime

import pytest

import find
import login
import share
import transcripts
import weekly_digest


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

    found = find.search(database, "SOC2 evidence", "", "", 10)
    assert [(item["session_id"], item["project"], item["cwd"]) for item in found] == [("session-a", "tandem", "/work/tandem")]
    assert "[SOC2]" in found[0]["snippets"][0]
    assert [item["session_id"] for item in find.search(database, "Halo", "", "", 10)] == ["session-b"]
    assert find.search(database, "Halo", "2026-12-01", "", 10) == []
    assert find.search(database, "12", "", "", 10) == []

    projects("work-halo", "session-b", [reply("Closed 12 tickets as duplicates", "2026-11-30T10:05:00Z")])
    find.refresh(database)
    assert [item["session_id"] for item in find.search(database, "12", "", "", 10)] == ["session-b"]
    assert [item["session_id"] for item in find.search(database, "duplicates", "", "", 10)] == ["session-b"]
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
        "project": "tandem",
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


def test_login_reports_expired_codes(data, monkeypatch, capsys):
    monkeypatch.setattr(login, "request", lambda *arguments, **options: (400, {"error": {"code": "code_expired"}}, "request-1"))
    monkeypatch.setattr("sys.argv", ["login.py", "--code", "k7qx-2m9p"])
    assert login.main() == 1
    assert json.loads(capsys.readouterr().out) == {"ok": False, "error": login.ERRORS["code_expired"], "request": "request-1"}


def test_login_writes_the_plugin_config(data, monkeypatch, capsys):
    calls = []

    def request(method, path, token="", body=None, timeout=5, client=""):
        calls.append(body)
        return 200, {"token": "token-1", "email": "user@example.com", "config": {"content_upload": True}}, "request-1"

    def run(command, **options):
        calls.append((command, options["env"]["TANDEM_INTERNAL"]))
        return subprocess.CompletedProcess(command, 0)

    monkeypatch.setattr(login, "request", request)
    monkeypatch.setattr(login.shutil, "which", lambda name: "claude")
    monkeypatch.setattr(login.subprocess, "run", run)
    monkeypatch.setattr("sys.argv", ["login.py", "--code", "k7qx-2m9p"])
    assert login.main() == 0
    assert json.loads(capsys.readouterr().out) == {"ok": True, "email": "user@example.com"}
    assert calls[0] == {"code": "K7QX-2M9P"}
    assert calls[1] == (["claude", "plugin", "install", "tandem-plugin@mspbots", "--config", "TANDEM_TOKEN=token-1", "--config", "TANDEM_EMAIL=user@example.com"], "1")
    assert json.loads((data / "config.json").read_text(encoding="utf-8"))["content_upload"] is True
