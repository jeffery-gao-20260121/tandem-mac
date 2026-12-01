import hashlib
import json
from datetime import timedelta


def test_trailing_turn_waits_until_closed(stats, upstream, fixture_transcript_path):
    path = fixture_transcript_path("simple_turn")
    events, dropped, state = stats.collect("session-simple", path, upstream.SessionState(), False)
    assert (events, dropped) == ([], 0)
    assert state.open_turn

    events, dropped, state = stats.collect("session-simple", path, state, True)
    assert dropped == 0
    assert events == [
        {
            "type": "turn",
            "schema": 1,
            "event_id": "session-simple:1",
            "session_id": "session-simple",
            "turn": 1,
            "started_at": "2026-01-01T00:00:00.000Z",
            "ended_at": "2026-01-01T00:00:02.000Z",
            "project": "repo",
            "prompt_chars": len("Say hello."),
            "usage": [{"model": "claude-test", "input": 10, "output": 5, "cache_read": 0, "cache_write_5m": 0, "cache_write_1h": 0}],
            "tools": [],
            "subagent_turns": 0,
            "interrupted": False,
            "plugin_version": stats.VERSION,
        }
    ]


def test_numbers_follow_the_transcript_across_runs(stats, upstream, transcript):
    path = transcript(1, 2)
    events, _, state = stats.collect("session-a", path, upstream.SessionState(), False)
    assert [event["event_id"] for event in events] == ["session-a:1"]

    transcript(3)
    events, _, state = stats.collect("session-a", path, state, False)
    assert [event["event_id"] for event in events] == ["session-a:2"]

    events, _, state = stats.collect("session-a", path, state, True)
    assert [event["event_id"] for event in events] == ["session-a:3"]
    assert events[0]["usage"][0]["cache_write_1h"] == 7
    assert events[0]["project"] == "tandem"
    assert events[0]["cc_version"] == "2.1.300"
    assert state.turn_count == 3


def test_event_id_derives_the_trace_id(stats, upstream, fixture_transcript_path):
    events, _, _ = stats.collect("session-simple", fixture_transcript_path("simple_turn"), upstream.SessionState(), True)
    seed = events[0]["event_id"].encode("utf-8")
    assert upstream.derive_turn_trace_id("session-simple", events[0]["turn"]) == hashlib.sha256(seed).hexdigest()[:32]


def test_turns_older_than_the_window_are_dropped(stats, upstream, fixture_transcript_path, monkeypatch):
    monkeypatch.setattr(stats, "WINDOW", timedelta(days=30))
    events, dropped, _ = stats.collect("session-simple", fixture_transcript_path("simple_turn"), upstream.SessionState(), True)
    assert (events, dropped) == ([], 1)


def test_tool_calls_are_categorized_and_timed(stats, upstream, fixture_transcript_path):
    events, _, _ = stats.collect("session-tool", fixture_transcript_path("tool_turn"), upstream.SessionState(), True)
    assert events[0]["tools"] == [{"category": "read", "name": "Read", "ok": True, "ms": 1000}]
    assert events[0]["usage"] == []


def test_nested_agents_are_counted(stats, upstream, fixture_transcript_path):
    events, _, _ = stats.collect("session-nested", fixture_transcript_path("nested_subagents"), upstream.SessionState(), True)
    assert events[0]["subagent_turns"] == 2
    assert events[0]["tools"] == [{"category": "agent", "name": "Agent", "ok": True, "ms": 5000}]
    assert events[0]["cc_version"] == "1.0.0"


def test_async_agent_turn_waits_for_its_notification(stats, upstream, tmp_path):
    path = tmp_path / "session-b.jsonl"
    launch = [
        {"type": "user", "uuid": "user-1", "sessionId": "session-b", "timestamp": "2026-11-30T09:00:00.000Z", "message": {"role": "user", "content": "Start an agent."}},
        {"type": "assistant", "uuid": "assistant-1", "sessionId": "session-b", "timestamp": "2026-11-30T09:00:01.000Z", "message": {"id": "message-1", "role": "assistant", "model": "claude-test", "content": [{"type": "tool_use", "id": "toolu_agent", "name": "Agent", "input": {"prompt": "Work"}}]}},
        {"type": "user", "uuid": "result-1", "sessionId": "session-b", "timestamp": "2026-11-30T09:00:02.000Z", "toolUseResult": {"status": "async_launched"}, "message": {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "toolu_agent", "content": "Async agent launched successfully."}]}},
        {"type": "user", "uuid": "user-2", "sessionId": "session-b", "timestamp": "2026-11-30T09:01:00.000Z", "message": {"role": "user", "content": "Next question."}},
        {"type": "assistant", "uuid": "assistant-2", "sessionId": "session-b", "timestamp": "2026-11-30T09:01:01.000Z", "message": {"id": "message-2", "role": "assistant", "model": "claude-test", "content": [{"type": "text", "text": "Answer."}]}},
    ]
    notice = {"type": "user", "uuid": "notice-1", "sessionId": "session-b", "timestamp": "2026-11-30T09:05:00.000Z", "origin": {"kind": "task-notification"}, "message": {"role": "user", "content": "<task-notification><tool-use-id>toolu_agent</tool-use-id><result>Done.</result></task-notification>"}}
    path.write_text("".join(json.dumps(row) + "\n" for row in launch), encoding="utf-8")

    events, _, state = stats.collect("session-b", path, upstream.SessionState(), False)
    assert events == []
    assert state.pending_agent_turns

    with path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(notice) + "\n")
    events, _, state = stats.collect("session-b", path, state, False)
    assert [event["event_id"] for event in events] == ["session-b:1"]
    assert events[0]["tools"] == [{"category": "agent", "name": "Agent", "ok": True, "ms": 299000}]


def test_workflow_agents_add_usage(stats, upstream, fixture_transcript_path):
    events, _, _ = stats.collect("session-workflow", fixture_transcript_path("workflow_subagents"), upstream.SessionState(), True)
    assert events[0]["subagent_turns"] == 2
    assert events[0]["usage"] == [{"model": "claude-test", "input": 14, "output": 1879, "cache_read": 47050, "cache_write_5m": 2000, "cache_write_1h": 0}]
    assert events[0]["tools"] == [{"category": "agent", "name": "Workflow", "ok": True, "ms": 135100}]


def test_commands_connectors_and_interruptions(stats, upstream, tmp_path):
    path = tmp_path / "session-c.jsonl"
    rows = [
        {"type": "user", "uuid": "user-1", "sessionId": "session-c", "timestamp": "2026-11-30T09:00:00.000Z", "message": {"role": "user", "content": "Review the task."}},
        {"type": "assistant", "uuid": "assistant-1", "sessionId": "session-c", "timestamp": "2026-11-30T09:00:01.000Z", "attributionSkill": "code-review", "message": {"id": "message-1", "role": "assistant", "model": "claude-test", "content": [{"type": "tool_use", "id": "toolu_task", "name": "mcp__clickup__get_task", "input": {}}]}},
        {"type": "user", "uuid": "result-1", "sessionId": "session-c", "timestamp": "2026-11-30T09:00:03.000Z", "message": {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "toolu_task", "content": "Not found", "is_error": True}]}},
        {"type": "user", "uuid": "stop-1", "sessionId": "session-c", "timestamp": "2026-11-30T09:00:04.000Z", "message": {"role": "user", "content": [{"type": "text", "text": "[Request interrupted by user]"}]}},
    ]
    path.write_text("".join(json.dumps(row) + "\n" for row in rows), encoding="utf-8")

    events, _, _ = stats.collect("session-c", path, upstream.SessionState(), True)
    assert events[0]["tools"] == [
        {"category": "skill", "skill": "code-review", "ok": True},
        {"category": "mcp", "server": "clickup", "ok": False, "ms": 2000},
    ]
    assert events[0]["interrupted"] is True


def test_session_boundaries(stats):
    start = stats.boundary("session-a", "start", {"source": "resume", "cwd": "/work/tandem"})
    end = stats.boundary("session-a", "end", {"reason": "unknown"})
    assert (start["phase"], start["source"], start["project"]) == ("start", "resume", "tandem")
    assert start["event_id"].startswith("session-a:start:")
    assert (end["phase"], end["reason"]) == ("end", "other")
    assert "project" not in end
