import json
import logging
import os
import subprocess
import sys
from pathlib import Path

import langfuse_hook as upstream

from tandem import background, progress

TIMEOUT = 60
WAIT = 30.0
QUEUE = 120.0


def sync(session: str, transcript: Path, state: upstream.SessionState, log: logging.LoggerAdapter, *, upload: bool, final: bool) -> bool:
    if upload:
        return launch(session, transcript, log, final=final)
    with progress.locked("langfuse", WAIT) as acquired:
        if not acquired:
            log.info("content busy, skipped")
            return False
        skip(session, transcript, state)
        return True


def launch(session: str, transcript: Path, log: logging.LoggerAdapter, *, final: bool) -> bool:
    return background.detach("content", {"session_id": session, "transcript_path": str(transcript), "final": final}, log)


def upload(payload: dict, log: logging.LoggerAdapter) -> None:
    session, transcript = str(payload.get("session_id") or ""), Path(str(payload.get("transcript_path") or ""))
    if not session:
        return
    with progress.locked("langfuse", QUEUE) as acquired:
        if not acquired:
            log.info("content busy, skipped")
            return
        send(session, transcript, log, final=bool(payload.get("final")))


def send(session: str, transcript: Path, log: logging.LoggerAdapter, *, final: bool) -> None:
    payload = {"session_id": session, "transcript_path": str(transcript), "hook_event_name": "SessionEnd" if final else "Stop"}
    try:
        result = subprocess.run(
            [sys.executable, upstream.__file__],
            input=json.dumps(payload),
            text=True,
            env={**os.environ, "CC_LANGFUSE_TRACE_SEED": session, "PYTHONUTF8": "1"},
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            timeout=TIMEOUT,
            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        log.info("content failed=%s", type(error).__name__)
        return
    log.info("content exit=%d final=%s", result.returncode, final)


def skip(session: str, transcript: Path, state: upstream.SessionState) -> None:
    key = upstream.get_session_state_key(session, str(transcript))
    position = upstream.SessionState(
        offset=state.offset,
        buffer=state.buffer,
        turn_count=state.turn_count,
        turn_numbers=dict(state.turn_numbers),
    )
    states = upstream.load_hook_state()
    if upstream.get_session_state(states, key).offset < position.offset:
        upstream.save_session_state(states, key, position)
