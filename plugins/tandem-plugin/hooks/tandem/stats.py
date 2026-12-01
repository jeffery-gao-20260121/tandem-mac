from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any

import langfuse_hook as upstream

from tandem.config import VERSION

CATEGORIES = {
    "Read": "read",
    "Grep": "read",
    "Glob": "read",
    "Edit": "edit",
    "Write": "edit",
    "NotebookEdit": "edit",
    "Bash": "shell",
    "PowerShell": "shell",
    "WebFetch": "web",
    "WebSearch": "web",
    "Skill": "skill",
    "Agent": "agent",
    "Task": "agent",
    "Workflow": "agent",
}
USAGE = {
    "input": "input",
    "output": "output",
    "cache_read_input_tokens": "cache_read",
    "input_cache_creation_5m": "cache_write_5m",
    "input_cache_creation_1h": "cache_write_1h",
    "cache_creation_input_tokens": "cache_write_5m",
}
SOURCES = {"startup", "resume", "clear", "compact", "fork"}
REASONS = {"clear", "resume", "logout", "prompt_input_exit", "other"}
TOOLS = 500
WINDOW = timedelta(days=30)


def moment(value: datetime) -> str:
    return value.astimezone(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")


def project(cwd: Any) -> str | None:
    if not isinstance(cwd, str) or not cwd:
        return None
    folder = Path(cwd)
    return "(home)" if folder == Path.home() else folder.name[:128] or None


def tally(rows: list[dict], usage: dict[str, dict[str, int]]) -> None:
    for row in rows:
        details = upstream.get_usage_details_from_row(row)
        if not details:
            continue
        counts = usage.setdefault(upstream.get_model(row)[:64], dict.fromkeys(("input", "output", "cache_read", "cache_write_5m", "cache_write_1h"), 0))
        for source, target in USAGE.items():
            counts[target] += details.get(source, 0)


def latest(rows: list[dict]) -> list[dict]:
    messages: dict[str, dict] = {}
    for index, row in enumerate(rows):
        if upstream.get_user_or_assistant_role_from_row(row) == "assistant":
            messages[upstream.get_message_id(row) or f"row:{index}"] = row
    return list(messages.values())


def elapsed(start: Any, end: Any) -> int | None:
    first, last = upstream.parse_timestamp(start), upstream.parse_timestamp(end)
    return max(0, round((last - first).total_seconds() * 1000)) if first and last else None


def call(use: dict, result: Any, started: Any) -> dict:
    name = str(use.get("name") or "")
    category = "mcp" if name.startswith("mcp__") else CATEGORIES.get(name, "other")
    item: dict[str, Any] = {"category": category, "ok": isinstance(result, dict) and result.get("is_error") is not True}
    if category == "mcp":
        item["server"] = name.split("__")[1][:128]
    elif category == "skill":
        item["skill"] = str((use.get("input") or {}).get("skill") or "")[:128]
    else:
        item["name"] = name[:128]
    finished = (result.get("final_timestamp") or result.get("timestamp")) if isinstance(result, dict) else None
    duration = elapsed(started, finished)
    if duration is not None:
        item["ms"] = duration
    return item


def agents(value: upstream.Turn, subagents: dict[str, dict], workflows: upstream.WorkflowAgentTranscriptsByRunId, usage: dict[str, dict[str, int]]) -> int:
    count = 0
    seen: set[Path] = set()
    queue = [value.assistant_msgs]
    while queue:
        for row in queue.pop():
            for use in upstream.get_tool_use_blocks(upstream.get_content_from_row(row)):
                key = str(use.get("id") or "")
                if use.get("name") in ("Agent", "Task"):
                    count += 1
                    found = [subagents[key]] if key in subagents else []
                elif use.get("name") == "Workflow":
                    result = value.tool_results_by_id.get(key)
                    found = (workflows.get(result.get("workflow_run_id")) if isinstance(result, dict) else None) or []
                    count += len(found)
                else:
                    continue
                for agent in found:
                    if agent["path"] in seen:
                        continue
                    seen.add(agent["path"])
                    rows = upstream.read_subagent_jsonl(agent["path"]) or []
                    tally(latest(rows), usage)
                    queue.append(rows)
    return count


def turn(session: str, number: int, value: upstream.Turn, subagents: dict[str, dict], workflows: upstream.WorkflowAgentTranscriptsByRunId) -> dict:
    usage: dict[str, dict[str, int]] = {}
    tally(value.assistant_msgs, usage)
    tools: list[dict] = []
    commands: set[str] = set()
    for message in value.assistant_msgs:
        command = message.get("attributionSkill")
        if isinstance(command, str) and command and command not in commands:
            commands.add(command)
            tools.append({"category": "skill", "skill": command[:128], "ok": True})
        for use in upstream.get_tool_use_blocks(upstream.get_content_from_row(message)):
            key = str(use.get("id") or "")
            tools.append(call(use, value.tool_results_by_id.get(key), value.tool_use_timestamps_by_id.get(key)))
    spawned = agents(value, subagents, workflows, usage)
    user = value.user_msg
    started = upstream.parse_timestamp(user)
    ended = max(upstream.get_turn_end_timestamp(value) or started, started)
    event = {
        "type": "turn",
        "schema": 1,
        "event_id": f"{session}:{number}",
        "session_id": session,
        "turn": number,
        "started_at": moment(started),
        "ended_at": moment(ended),
        "project": project(user.get("cwd")),
        "prompt_chars": len(upstream.extract_text_from_content(upstream.get_content_from_row(user))),
        "usage": [{"model": model, **counts} for model, counts in usage.items()],
        "tools": tools[:TOOLS],
        "subagent_turns": spawned,
        "interrupted": any(upstream.is_interrupted_turn_row(row) for row in value.rows),
        "plugin_version": VERSION,
        "cc_version": str(user.get("version") or "")[:32] or None,
    }
    return {key: item for key, item in event.items() if item is not None}


def collect(session: str, transcript: Path, state: upstream.SessionState, final: bool) -> tuple[list[dict], int, upstream.SessionState]:
    subagents = upstream.get_subagent_transcripts_by_tool_use_id(transcript)
    workflows = upstream.WorkflowAgentTranscriptsByRunId(transcript)
    turns, state = upstream.get_new_turns_from_transcript(transcript, state, subagents, flush_deferred_agent_turns=final, session_id=session)
    ready = upstream.get_turns_to_emit(turns, state, flush_deferred_agent_turns=final)
    state.turn_count += len(ready)
    cutoff = datetime.now(timezone.utc) - WINDOW
    events: list[dict] = []
    for value in ready:
        number = state.turn_numbers.get(str(value.user_msg.get("uuid")))
        started = upstream.parse_timestamp(value.user_msg)
        if number and started and started >= cutoff:
            events.append(turn(session, number, value, subagents, workflows))
    return events, len(ready) - len(events), state


def boundary(session: str, phase: str, payload: dict) -> dict:
    now = datetime.now(timezone.utc)
    event = {
        "type": "session",
        "schema": 1,
        "event_id": f"{session}:{phase}:{round(now.timestamp() * 1000)}",
        "phase": phase,
        "session_id": session,
        "at": moment(now),
        "project": project(payload.get("cwd")),
    }
    if phase == "start" and payload.get("source") in SOURCES:
        event["source"] = payload["source"]
    if phase == "end":
        event["reason"] = payload.get("reason") if payload.get("reason") in REASONS else "other"
    return {key: item for key, item in event.items() if item is not None}
