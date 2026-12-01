import json
import logging
import sys
import time
from pathlib import Path

import langfuse_hook as upstream

from tandem import config, content, progress, sender, stats
from tandem.config import Settings

QUOTA = 500
WAIT = 3.0
IDLE = 3600


def client(queue: list[dict]) -> str:
    return next((str(event["cc_version"]) for event in reversed(queue) if event.get("cc_version")), "")


def track(
    session: str,
    transcript: Path,
    settings: Settings,
    log: logging.LoggerAdapter,
    *,
    quota: int = QUOTA,
    extra: list[dict] | None = None,
    final: bool = False,
    wait: float = WAIT,
) -> int:
    with progress.locked(session, wait) as acquired:
        if not acquired:
            log.info("locked session=%s, skipped", session[-8:])
            return 0
        record = progress.read(session)
        state = upstream.get_session_state({"stats": record["stats"]}, "stats")
        events: list[dict] = []
        if transcript.is_file():
            events, dropped, state = stats.collect(session, transcript, state, final)
            if dropped:
                log.info("dropped=%d older than 30 days", dropped)
        holder: dict = {}
        upstream.update_session_state(holder, "stats", state)
        record.update(stats=holder["stats"], transcript_path=str(transcript), queue=record["queue"] + events + (extra or []), closed=final, ended=False)
        progress.write(session, record)
        if sender.halted(settings.token):
            return 0
        sent = sender.deliver(settings.token, record["queue"][:quota], client(record["queue"]), log) if quota > 0 else 0
        record["queue"] = record["queue"][sent:]
        done = not transcript.is_file() or (not record["queue"] and content.sync(session, transcript, state, settings.upload, final, log))
        record["ended"] = final and done and not record["queue"]
        progress.write(session, record)
        return sent


def pending(session: str) -> tuple[Path, bool] | None:
    record = progress.read(session)
    transcript = Path(str(record.get("transcript_path") or ""))
    try:
        modified = transcript.stat().st_mtime
        saved = progress.path(session).stat().st_mtime
    except OSError:
        return (transcript, True) if record["queue"] else None
    final = bool(record.get("closed")) or time.time() - modified > IDLE
    if record["queue"] or modified > saved or (final and not record.get("ended")):
        return transcript, final
    return None


def start(payload: dict, settings: Settings, log: logging.LoggerAdapter) -> None:
    status, body, request_id = sender.request("GET", "/v1/config", settings.token, timeout=5)
    log.info("config status=%d request=%s", status, request_id)
    if status == 200:
        config.remember(body)
        settings = config.load()
    progress.prune(stats.WINDOW.total_seconds())
    session = str(payload.get("session_id") or "")
    quota = QUOTA
    if session:
        transcript = Path(str(payload.get("transcript_path") or ""))
        quota -= track(session, transcript, settings, log, quota=quota, extra=[stats.boundary(session, "start", payload)])
    for other in progress.sessions():
        found = None if other == session else pending(other)
        if found is not None:
            transcript, final = found
            quota -= track(other, transcript, settings, log, quota=quota, final=final, wait=0)
    sender.share(settings.token, log)


def report(payload: dict, settings: Settings, log: logging.LoggerAdapter, final: bool) -> None:
    session = str(payload.get("session_id") or "")
    if not session or not payload.get("transcript_path"):
        return
    extra = [stats.boundary(session, "end", payload)] if final else []
    track(session, Path(str(payload["transcript_path"])), settings, log, extra=extra, final=final)
    sender.share(settings.token, log)


def handle(command: str, payload: dict, settings: Settings, log: logging.LoggerAdapter) -> None:
    if command == "session-start":
        start(payload, settings, log)
    elif command in ("stop", "session-end"):
        report(payload, settings, log, command == "session-end")


def selftest(settings: Settings) -> int:
    status, body, request_id = sender.request("GET", "/v1/config", settings.token, timeout=5)
    if status == 200:
        config.remember(body)
    result = {
        "ok": status == 200,
        "token": bool(settings.token),
        "gateway": status,
        "python": sys.version.split()[0],
        "data": str(config.DATA),
        "request": request_id,
    }
    sys.stdout.reconfigure(encoding="utf-8")
    print(json.dumps(result))
    return 0 if result["ok"] else 1
