import os
import time

from tandem import progress


def test_records_round_trip(data):
    assert progress.read("session-a") == {"format": 1, "stats": {}, "queue": []}
    progress.write("session-a", {"format": 1, "stats": {"offset": 5}, "queue": [{"event_id": "session-a:1"}]})
    record = progress.read("session-a")
    assert (record["stats"], record["queue"]) == ({"offset": 5}, [{"event_id": "session-a:1"}])
    assert record["updated_at"]
    assert progress.sessions() == ["session-a"]


def test_unreadable_records_start_over(data):
    progress.FOLDER.mkdir(parents=True)
    progress.path("session-a").write_text('{"format": 99, "queue": [1]}', encoding="utf-8")
    assert progress.read("session-a") == {"format": 1, "stats": {}, "queue": []}
    progress.path("session-a").write_text("{broken", encoding="utf-8")
    assert progress.read("session-a")["queue"] == []


def test_lock_is_exclusive(data):
    with progress.locked("session-a", 0) as first:
        assert first
        started = time.monotonic()
        with progress.locked("session-a", 0.3) as second:
            assert not second
        assert time.monotonic() - started >= 0.3
    with progress.locked("session-a", 0) as again:
        assert again


def test_prune_removes_stale_records(data):
    for session in ("old", "new"):
        progress.write(session, {"format": 1, "stats": {}, "queue": []})
        with progress.locked(session, 0):
            pass
    past = time.time() - 40 * 86400
    os.utime(progress.path("old"), (past, past))
    progress.prune(30 * 86400)
    assert progress.sessions() == ["new"]
    assert sorted(item.name for item in progress.FOLDER.iterdir()) == ["new.json", "new.lock"]
