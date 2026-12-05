import json
import subprocess
import sys

import pytest


def test_send_runs_the_trace_wrapper(upstream, log, monkeypatch, tmp_path):
    from tandem import background, content

    calls = []

    def run(command, **options):
        calls.append((command, options))
        return subprocess.CompletedProcess(command, 0)

    monkeypatch.setattr(content.subprocess, "run", run)
    path = tmp_path / "session-a.jsonl"
    assert content.send("session-a", path, log, final=True) is True
    command, options = calls[0]
    assert command == [sys.executable, str(background.HOOK), "trace"]
    assert json.loads(options["input"]) == {"session_id": "session-a", "transcript_path": str(path), "hook_event_name": "SessionEnd"}
    assert options["env"]["CC_LANGFUSE_TRACE_SEED"] == "session-a"
    assert options["env"]["LANGFUSE_OTEL_COMPRESSION"] == "gzip"
    assert options["timeout"] == content.TIMEOUT


def test_send_reports_a_hung_hook(upstream, log, monkeypatch, tmp_path):
    from tandem import content

    def run(command, **options):
        raise subprocess.TimeoutExpired(command, options["timeout"])

    monkeypatch.setattr(content.subprocess, "run", run)
    assert content.send("session-a", tmp_path / "session-a.jsonl", log, final=False) is False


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


@pytest.fixture
def workers(data, monkeypatch):
    from tandem import background

    calls = []
    monkeypatch.setattr(background, "detach", lambda command, payload, log: calls.append((command, payload)) or True)
    return calls


def test_launch_enqueues_and_starts_one_worker(workers, log, tmp_path):
    from tandem import content, progress

    path = tmp_path / "session-a.jsonl"
    assert content.launch("session-a", path, log, final=True) is True
    assert dict(content.queue()["session-a"], stamp=0) == {"transcript_path": str(path), "final": True, "stamp": 0}
    assert workers == [("drain", {})]

    with progress.locked("langfuse", 0):
        assert content.launch("session-b", path, log, final=False) is True
    assert "session-b" in content.queue()
    assert workers == [("drain", {})]


def test_resume_starts_a_worker_only_for_a_queue(workers, log, tmp_path):
    from tandem import content

    content.resume(log)
    assert workers == []
    content.queue()["session-a"] = {"transcript_path": str(tmp_path / "a.jsonl"), "final": True, "stamp": 1}
    content.resume(log)
    assert workers == [("drain", {})]


def test_sync_without_upload_drops_the_queued_entry(upstream, workers, log, monkeypatch, tmp_path):
    from tandem import content

    monkeypatch.setattr(content, "skip", lambda session, path, state: None)
    path = tmp_path / "session-a.jsonl"
    assert content.sync("session-a", path, upstream.SessionState(), log, upload=False, final=False) is True
    assert not content.UPLOADS.exists()
    content.launch("session-a", path, log, final=False)
    assert content.sync("session-a", path, upstream.SessionState(), log, upload=False, final=False) is True
    assert "session-a" not in content.queue()


def test_drain_sends_oldest_first_and_pauses_only_between_sends(workers, log, monkeypatch, tmp_path):
    from tandem import content

    sent, pauses = [], []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: sent.append((session, final)) or True)
    monkeypatch.setattr(content.time, "sleep", pauses.append)
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    content.launch("session-b", tmp_path / "b.jsonl", log, final=True)
    content.drain("token-1", log)
    assert sent == [("session-a", False), ("session-b", True)]
    assert pauses == [content.PACE]
    assert len(content.queue()) == 0


def test_drain_moves_a_session_updated_while_it_was_sending_to_the_back(workers, log, monkeypatch, tmp_path):
    from tandem import content

    sent = []

    def send(session, path, log, final):
        sent.append(session)
        if len(sent) == 1:
            content.queue()[session] = {**content.queue()[session], "stamp": 999}
        return True

    monkeypatch.setattr(content, "send", send)
    monkeypatch.setattr(content, "PACE", 0)
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    content.launch("session-b", tmp_path / "b.jsonl", log, final=False)
    content.drain("token-1", log)
    assert sent == ["session-a", "session-b", "session-a"]
    assert len(content.queue()) == 0


def test_drain_stops_on_a_failure_and_retries_the_entry_last(workers, log, monkeypatch, tmp_path):
    from tandem import content

    monkeypatch.setattr(content, "send", lambda session, path, log, final: False)
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    content.launch("session-b", tmp_path / "b.jsonl", log, final=False)
    content.drain("token-1", log)
    assert list(content.queue()) == ["session-b", "session-a"]


def test_drain_waits_while_paused(workers, log, monkeypatch, tmp_path):
    from tandem import content, sender

    sent = []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: sent.append(session) or True)
    sender.fail(60)
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    content.drain("token-1", log)
    assert sent == []
    assert "session-a" in content.queue()


def test_drain_waits_while_the_token_is_halted(workers, log, monkeypatch, tmp_path):
    from tandem import content, sender

    sent = []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: sent.append(session) or True)
    sender.HALT.parent.mkdir(parents=True, exist_ok=True)
    sender.HALT.write_text(sender.fingerprint("token-1"), encoding="utf-8")
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    content.drain("token-1", log)
    assert sent == []
    assert "session-a" in content.queue()


def test_drain_is_a_single_worker(workers, log, monkeypatch, tmp_path):
    from tandem import content, progress

    sent = []
    monkeypatch.setattr(content, "send", lambda session, path, log, final: sent.append(session) or True)
    content.launch("session-a", tmp_path / "a.jsonl", log, final=False)
    with progress.locked("langfuse", 0):
        content.drain("token-1", log)
    assert sent == []


def test_trace_runs_upstream_with_an_uncapped_flush(upstream, monkeypatch):
    from tandem import content

    monkeypatch.setattr(content, "watch", lambda: [True])
    seen = {}

    def main():
        seen["flush"] = upstream.flush_and_shutdown_langfuse_client
        return 7

    monkeypatch.setattr(upstream, "main", main)
    assert content.trace() == 7
    assert seen["flush"] is content.flush


def test_trace_sends_each_message_once(upstream, monkeypatch, tmp_path):
    from tandem import content

    emitted = []
    monkeypatch.setattr(upstream, "emit_turn_observations", lambda *arguments, **keywords: emitted.append((arguments, keywords)))
    monkeypatch.setattr(content, "watch", lambda: [True])
    seen = {}

    def main():
        seen["history"] = upstream.build_session_history(tmp_path / "session-a.jsonl", {})
        upstream.emit_turn_observations("client", "span", "turn", generation_name="Agent", history_prefix=[{"role": "user", "content": "earlier"}])
        return 0

    monkeypatch.setattr(upstream, "main", main)
    assert content.trace() == 0
    assert seen["history"] is None
    assert emitted == [(("client", "span", "turn"), {"generation_name": "Agent", "history_prefix": None})]


def test_a_failed_export_rolls_the_progress_back(data, upstream, monkeypatch):
    from tandem import content, sender

    exports = [True]
    upstream.save_hook_state({"session-a": {"offset": 10}})
    monkeypatch.setattr(content, "watch", lambda: exports)

    def main():
        upstream.save_hook_state({"session-a": {"offset": 99}})
        exports.append(False)
        return 0

    monkeypatch.setattr(upstream, "main", main)
    assert content.trace() == 1
    assert upstream.load_hook_state()["session-a"]["offset"] == 10
    assert sender.paused()


def test_flush_drains_then_shuts_down(upstream):
    from tandem import content

    calls = []

    class Client:
        def flush(self):
            calls.append("flush")

        def shutdown(self):
            calls.append("shutdown")

    content.flush(Client())
    content.flush(None)
    assert calls == ["flush", "shutdown"]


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
