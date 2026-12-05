import json
from collections.abc import Iterator
from datetime import datetime
from pathlib import Path
from typing import Any

from tandem import config

PROJECTS = config.CLAUDE / "projects"


def files() -> list[Path]:
    return sorted(PROJECTS.glob("*/*.jsonl")) if PROJECTS.is_dir() else []


def rows(path: Path) -> Iterator[dict]:
    with path.open(encoding="utf-8", errors="replace") as handle:
        for line in handle:
            try:
                row = json.loads(line)
            except ValueError:
                continue
            if isinstance(row, dict):
                yield row


def moment(row: dict) -> datetime | None:
    value = row.get("timestamp")
    if not isinstance(value, str):
        return None
    try:
        return datetime.fromisoformat(value).astimezone()
    except ValueError:
        return None


def text(content: Any) -> str:
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "\n".join(str(block.get("text") or "") for block in content if isinstance(block, dict) and block.get("type") == "text")
    return ""


def prompt(row: dict) -> str:
    if row.get("type") != "user" or row.get("isMeta") or row.get("isSidechain"):
        return ""
    content = (row.get("message") or {}).get("content")
    if isinstance(content, list) and any(isinstance(block, dict) and block.get("type") == "tool_result" for block in content):
        return ""
    value = text(content).strip()
    return "" if value.startswith(("<local-command", "<command-", "<task-notification", "[Request interrupted")) else value


def answer(row: dict) -> str:
    if row.get("type") != "assistant" or row.get("isSidechain"):
        return ""
    return text((row.get("message") or {}).get("content")).strip()


def command(row: dict) -> str:
    value = row.get("attributionSkill")
    return value if isinstance(value, str) else ""


def server(name: str) -> str:
    return name.split("__")[1] if name.startswith("mcp__") else ""


def skill(use: dict) -> str:
    value = (use.get("input") or {}).get("skill") if use.get("name") == "Skill" else None
    return value if isinstance(value, str) else ""


def uses(row: dict) -> Iterator[dict]:
    content = (row.get("message") or {}).get("content")
    if row.get("type") == "assistant" and isinstance(content, list):
        yield from (block for block in content if isinstance(block, dict) and block.get("type") == "tool_use")


def skills(row: dict) -> set[str]:
    return {name for name in (command(row), *(skill(use) for use in uses(row))) if name}


def connectors(row: dict) -> set[str]:
    return {name for use in uses(row) if (name := server(str(use.get("name") or "")))}


def own(path: Path, rows: list[dict] | None) -> list[dict] | None:
    try:
        meta = json.loads(path.with_name(path.name.removesuffix(".jsonl") + ".meta.json").read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return rows
    launch = meta.get("toolUseId") if isinstance(meta, dict) and meta.get("isFork") else None
    if not launch:
        return rows
    start = next((index for index, row in enumerate(rows or []) if any(use.get("id") == launch for use in uses(row))), None)
    if start is None:
        return rows
    return [detach(row, launch) for row in rows[start + 1 :]]


def detach(row: dict, launch: str) -> dict:
    content = (row.get("message") or {}).get("content")
    if row.get("type") != "user" or not isinstance(content, list):
        return row
    kept = [block for block in content if not (isinstance(block, dict) and block.get("type") == "tool_result" and block.get("tool_use_id") == launch)]
    return row if len(kept) == len(content) else {**row, "message": {**row["message"], "content": kept}}
