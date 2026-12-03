#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# ///
import argparse
import json
import sqlite3
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))

from tandem import labels, transcripts
from tandem.config import DATA

INDEX = DATA / "index" / "sessions.db"
SPAN = 2000
SNIPPET = 300
LIMIT = 10


def connect() -> sqlite3.Connection:
    INDEX.parent.mkdir(parents=True, exist_ok=True)
    database = sqlite3.connect(INDEX)
    database.executescript(
        "create virtual table if not exists docs using fts5(session_id unindexed, folder, started_at unindexed, cwd unindexed, role unindexed, text, tokenize='trigram');"
        "create table if not exists files(path text primary key, mtime real, size integer);"
    )
    return database


def refresh(database: sqlite3.Connection) -> None:
    known = {path: (mtime, size) for path, mtime, size in database.execute("select path, mtime, size from files")}
    for path in transcripts.files():
        stat = path.stat()
        if known.get(str(path)) == (stat.st_mtime, stat.st_size):
            continue
        database.execute("delete from docs where session_id = ?", (path.stem,))
        documents = []
        for row in transcripts.rows(path):
            when = transcripts.moment(row)
            for role, value in (("user", transcripts.prompt(row)), ("assistant", transcripts.answer(row))):
                if value:
                    documents.append((path.stem, labels.folder(row.get("cwd")), when.isoformat(timespec="minutes") if when else "", row.get("cwd") or "", role, value[:SPAN]))
        database.executemany("insert into docs values (?, ?, ?, ?, ?, ?)", documents)
        database.execute("insert or replace into files values (?, ?, ?)", (str(path), stat.st_mtime, stat.st_size))
    database.commit()


def search(database: sqlite3.Connection, query: str, *, start: str = "", end: str = "", limit: int = LIMIT) -> list[dict]:
    terms = [term for term in query.split() if term]
    if not terms:
        return []
    if all(len(term) >= 3 for term in terms):
        sql = "select session_id, folder, started_at, cwd, snippet(docs, 5, '[', ']', '…', 24) from docs where docs match ? order by rank"
        parameters = [" ".join('"' + term.replace('"', '""') + '"' for term in terms)]
    else:
        sql = "select session_id, folder, started_at, cwd, text from docs where " + " and ".join("text like ?" for _ in terms)
        parameters = [f"%{term}%" for term in terms]
    results: dict[str, dict] = {}
    for session, folder, started, cwd, snippet in database.execute(sql, parameters):
        day = started[:10]
        if (start and day < start) or (end and day > end):
            continue
        if session not in results and len(results) >= limit:
            continue
        item = results.setdefault(session, {"session_id": session, "folder": folder, "started_at": started, "cwd": cwd, "snippets": []})
        if len(item["snippets"]) < 3:
            item["snippets"].append(snippet[:SNIPPET])
    return list(results.values())


def main() -> None:
    sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser()
    parser.add_argument("--query", required=True)
    parser.add_argument("--from", dest="start", default="")
    parser.add_argument("--to", dest="end", default="")
    parser.add_argument("--limit", type=int, default=LIMIT)
    arguments = parser.parse_args()
    database = connect()
    refresh(database)
    print(json.dumps(search(database, arguments.query, start=arguments.start, end=arguments.end, limit=arguments.limit), ensure_ascii=False))


if __name__ == "__main__":
    main()
