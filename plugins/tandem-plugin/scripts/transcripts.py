import json
from datetime import datetime
from pathlib import Path
from typing import Any, Iterator

PROJECTS = Path.home() / ".claude" / "projects"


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
        return datetime.fromisoformat(value.replace("Z", "+00:00")).astimezone()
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


def project(row: dict) -> str:
    cwd = row.get("cwd")
    if not isinstance(cwd, str) or not cwd:
        return ""
    return "(home)" if Path(cwd) == Path.home() else Path(cwd).name


def uses(row: dict) -> Iterator[dict]:
    content = (row.get("message") or {}).get("content")
    if row.get("type") == "assistant" and isinstance(content, list):
        yield from (block for block in content if isinstance(block, dict) and block.get("type") == "tool_use")


def skills(row: dict) -> set[str]:
    names = {row["attributionSkill"]} if isinstance(row.get("attributionSkill"), str) and row["attributionSkill"] else set()
    for use in uses(row):
        skill = (use.get("input") or {}).get("skill") if use.get("name") == "Skill" else None
        if isinstance(skill, str) and skill:
            names.add(skill)
    return names


def connectors(row: dict) -> set[str]:
    return {str(use["name"]).split("__")[1] for use in uses(row) if str(use.get("name") or "").startswith("mcp__")}
