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


def test_sync_runs_one_content_channel_at_a_time(upstream, data, log, monkeypatch, tmp_path):
    from tandem import content, progress

    calls = []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: calls.append(("send", final)))
    monkeypatch.setattr(content, "skip", lambda session, path, state: calls.append(("skip", state.offset)))
    monkeypatch.setattr(content, "WAIT", 0)
    path = tmp_path / "session-a.jsonl"
    state = upstream.SessionState(offset=7)
    with progress.locked("langfuse", 0):
        assert content.sync("session-a", path, state, log, upload=True, final=False) is False
    assert content.sync("session-a", path, state, log, upload=True, final=True) is True
    assert content.sync("session-a", path, state, log, upload=False, final=False) is True
    assert calls == [("send", True), ("skip", 7)]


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
