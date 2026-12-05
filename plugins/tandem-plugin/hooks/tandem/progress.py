import json
import os
import time
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path

from tandem.config import DATA

FOLDER = DATA / "state"


def path(session: str) -> Path:
    return FOLDER / f"{session}.json"


def read(session: str) -> dict:
    try:
        record = json.loads(path(session).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        record = None
    return record if isinstance(record, dict) else {"stats": {}, "queue": [], "client": ""}


def write(session: str, record: dict) -> None:
    FOLDER.mkdir(parents=True, exist_ok=True)
    temporary = path(session).with_suffix(".tmp")
    temporary.write_text(json.dumps(record, ensure_ascii=False), encoding="utf-8")
    os.replace(temporary, path(session))


def sessions() -> list[str]:
    return [item.stem for item in sorted(FOLDER.glob("*.json"), key=lambda item: item.stat().st_mtime)]


def prune(age: float) -> None:
    cutoff = time.time() - age
    for item in list(FOLDER.glob("*.json")):
        try:
            if item.stat().st_mtime >= cutoff:
                continue
            item.unlink()
            item.with_suffix(".lock").unlink(missing_ok=True)
            item.with_suffix(".tmp").unlink(missing_ok=True)
        except OSError:
            continue


def hold(handle, *, release: bool) -> None:
    if os.name == "nt":
        import msvcrt

        handle.seek(0)
        msvcrt.locking(handle.fileno(), msvcrt.LK_UNLCK if release else msvcrt.LK_NBLCK, 1)
    else:
        import fcntl

        fcntl.flock(handle.fileno(), fcntl.LOCK_UN if release else fcntl.LOCK_EX | fcntl.LOCK_NB)


@contextmanager
def locked(name: str, wait: float) -> Iterator[bool]:
    FOLDER.mkdir(parents=True, exist_ok=True)
    deadline = time.monotonic() + wait
    with open(FOLDER / f"{name}.lock", "a+b") as handle:
        while True:
            try:
                hold(handle, release=False)
                break
            except OSError:
                if time.monotonic() >= deadline:
                    yield False
                    return
                time.sleep(0.1)
        try:
            yield True
        finally:
            hold(handle, release=True)
