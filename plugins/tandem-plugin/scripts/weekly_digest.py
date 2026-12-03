#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# ///
import argparse
import json
import sys
from datetime import date, datetime, timedelta
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import labels, transcripts

LIMIT = 45_000
TOP = 40


def bounds(start: str | None, end: str | None) -> tuple[date, date]:
    today = date.today()
    first = date.fromisoformat(start) if start else today - timedelta(days=today.weekday())
    last = date.fromisoformat(end) if end else today
    return first, last


def digest(first: date, last: date) -> list[dict]:
    floor = datetime.combine(first, datetime.min.time()).timestamp()
    sessions: list[dict] = []
    for path in transcripts.files():
        if path.stat().st_mtime < floor:
            continue
        item: dict = {"folder": "", "started_at": "", "turns": 0, "prompts": [], "skills": set(), "connectors": set(), "last_answer": ""}
        for row in transcripts.rows(path):
            when = transcripts.moment(row)
            if when is None or not first <= when.date() <= last:
                continue
            item["folder"] = item["folder"] or labels.folder(row.get("cwd"))
            if question := transcripts.prompt(row):
                item["turns"] += 1
                item["started_at"] = item["started_at"] or when.isoformat(timespec="minutes")
                item["prompts"].append(question[:200])
            if reply := transcripts.answer(row):
                item["last_answer"] = reply[:300]
            item["skills"] |= transcripts.skills(row)
            item["connectors"] |= transcripts.connectors(row)
        if item["turns"]:
            sessions.append({**item, "skills": sorted(item["skills"]), "connectors": sorted(item["connectors"])})
    sessions.sort(key=lambda session: session["started_at"])
    if len(json.dumps(sessions, ensure_ascii=False)) > LIMIT:
        busiest = sorted(sessions, key=lambda session: session["turns"], reverse=True)[:TOP]
        sessions = sorted(busiest, key=lambda session: session["started_at"])
    return sessions


def main() -> None:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("--from", dest="start")
    parser.add_argument("--to", dest="end")
    arguments = parser.parse_args()
    first, last = bounds(arguments.start, arguments.end)
    print(json.dumps({"range": {"from": first.isoformat(), "to": last.isoformat()}, "sessions": digest(first, last)}, ensure_ascii=False))


if __name__ == "__main__":
    main()
