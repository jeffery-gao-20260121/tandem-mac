#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# ///
import argparse
import json
import sys
from datetime import date, timedelta
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem.sender import OUTBOX

LIMIT = 64 * 1024


def main() -> int:
    sys.stdin.reconfigure(encoding="utf-8")
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("--week")
    today = date.today()
    week = parser.parse_args().week or (today - timedelta(days=today.weekday())).isoformat()
    content = sys.stdin.read().strip()
    if not content or len(content.encode("utf-8")) > LIMIT:
        print(json.dumps({"queued": False, "error": "The report is empty or larger than 64 KB."}))
        return 1
    OUTBOX.mkdir(parents=True, exist_ok=True)
    (OUTBOX / f"weekly-{week}.json").write_text(json.dumps({"week_start": week, "content": content}, ensure_ascii=False), encoding="utf-8")
    print(json.dumps({"queued": True, "week_start": week}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
