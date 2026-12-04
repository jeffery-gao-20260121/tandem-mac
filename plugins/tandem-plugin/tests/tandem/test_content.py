import io
import json
import subprocess
import sys


def test_send_runs_the_upstream_hook(upstream, log, monkeypatch, tmp_path):
    from tandem import content

    calls = []

    def run(command, **options):
        calls.append((command, options))
        return subprocess.CompletedProcess(command, 0)

    monkeypatch.setattr(content.subprocess, "run", run)
    path = tmp_path / "session-a.jsonl"
    content.send("session-a", path, log, final=True)
    command, options = calls[0]
    assert command == [sys.executable, upstream.__file__]
    assert json.loads(options["input"]) == {"session_id": "session-a", "transcript_path": str(path), "hook_event_name": "SessionEnd"}
    assert options["env"]["CC_LANGFUSE_TRACE_SEED"] == "session-a"
    assert options["timeout"] == content.TIMEOUT


def test_send_survives_a_hung_hook(upstream, log, monkeypatch, tmp_path):
    from tandem import content

    def run(command, **options):
        raise subprocess.TimeoutExpired(command, options["timeout"])

    monkeypatch.setattr(content.subprocess, "run", run)
    content.send("session-a", tmp_path / "session-a.jsonl", log, final=False)


def test_sync_launches_uploads_and_skips_under_the_lock(upstream, data, log, monkeypatch, tmp_path):
    from tandem import content, progress

    calls = []
    monkeypatch.setattr(content, "launch", lambda session, path, log, final: calls.append(("launch", final)) or True)
    monkeypatch.setattr(content, "skip", lambda session, path, state: calls.append(("skip", state.offset)))
    monkeypatch.setattr(content, "WAIT", 0)
    path = tmp_path / "session-a.jsonl"
    state = upstream.SessionState(offset=7)
    with progress.locked("langfuse", 0):
        assert content.sync("session-a", path, state, log, upload=False, final=False) is False
        assert content.sync("session-a", path, state, log, upload=True, final=True) is True
    assert content.sync("session-a", path, state, log, upload=False, final=False) is True
    assert calls == [("launch", True), ("skip", 7)]


def test_launch_detaches_the_upload(log, monkeypatch, tmp_path):
    from tandem import background, content

    calls = []
    monkeypatch.setattr(background, "detach", lambda command, payload, log: calls.append((command, payload)) or True)
    path = tmp_path / "session-a.jsonl"
    assert content.launch("session-a", path, log, final=True) is True
    assert calls == [("content", {"session_id": "session-a", "transcript_path": str(path), "final": True})]


def test_upload_sends_under_the_lock(upstream, data, log, monkeypatch, tmp_path):
    from tandem import content, flow, progress

    calls = []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: calls.append((session, path, final)))
    monkeypatch.setattr(content, "QUEUE", 0)
    path = tmp_path / "session-a.jsonl"
    payload = {"session_id": "session-a", "transcript_path": str(path), "final": True}
    with progress.locked("langfuse", 0):
        content.upload(payload, log)
    assert calls == []
    flow.handle("content", payload, None, log)
    assert calls == [("session-a", path, True)]


def test_skip_moves_the_content_channel_forward(stats, upstream, transcript):
    from tandem import content

    path = transcript(1, 2)
    state = stats.collect("session-a", path, upstream.SessionState(), final=False).state
    content.skip("session-a", path, state)
    key = upstream.get_session_state_key("session-a", str(path))
    skipped = upstream.get_session_state(upstream.load_hook_state(), key)
    assert (skipped.offset, skipped.turn_numbers, skipped.open_turn) == (state.offset, state.turn_numbers, {})

    transcript(3)
    turns, after = upstream.get_new_turns_from_transcript(path, skipped, {}, session_id="session-a")
    assert turns == []
    assert after.turn_numbers["user-3"] == 3

    content.skip("session-a", path, upstream.SessionState())
    assert upstream.get_session_state(upstream.load_hook_state(), key).offset == state.offset
