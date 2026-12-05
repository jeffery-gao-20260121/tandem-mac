import contextlib
import json
import logging
import os
import subprocess
import sys
import time
from collections.abc import Callable
from functools import cache
from pathlib import Path
from typing import Any

import langfuse_hook as upstream
from diskcache import Index

from tandem import background, config, progress, sender

TIMEOUT = 900
WAIT = 30.0
DRAIN = 5.0
PACE = 3.0
UPLOADS = config.DATA / "uploads"
TUNING = {
    "LANGFUSE_FLUSH_AT": "64",
    "OTEL_BSP_MAX_QUEUE_SIZE": "65536",
    "LANGFUSE_OTEL_COMPRESSION": "gzip",
    "LANGFUSE_OTEL_MAX_BATCH_SIZE_BYTES": "10485760",
    "LANGFUSE_TIMEOUT": "70",
}


@cache
def queue() -> Index:
    return Index(str(UPLOADS))


def sync(session: str, transcript: Path, state: upstream.SessionState, log: logging.LoggerAdapter, *, upload: bool, final: bool) -> bool:
    if upload:
        return launch(session, transcript, log, final=final)
    if UPLOADS.exists():
        queue().pop(session, None)
    with progress.locked("langfuse", WAIT) as acquired:
        if not acquired:
            log.info("content busy, skipped")
            return False
        skip(session, transcript, state)
        return True


def launch(session: str, transcript: Path, log: logging.LoggerAdapter, *, final: bool) -> bool:
    queue()[session] = {"transcript_path": str(transcript), "final": final, "stamp": time.time_ns()}
    return wake(log)


def resume(log: logging.LoggerAdapter) -> None:
    if len(queue()):
        wake(log)


def wake(log: logging.LoggerAdapter) -> bool:
    with progress.locked("langfuse", 0) as free:
        running = not free
    if running:
        return True
    return background.detach("drain", {}, log)


def drain(token: str, log: logging.LoggerAdapter) -> None:
    wait = DRAIN
    while True:
        with progress.locked("langfuse", wait) as acquired:
            if not acquired:
                log.info("drain busy, skipped")
                return
            if not upload(token, log):
                return
        if not len(queue()):
            return
        wait = 0


def upload(token: str, log: logging.LoggerAdapter) -> bool:
    pending = queue()
    while not sender.paused() and not sender.halted(token):
        try:
            session, item = pending.peekitem(last=False)
        except KeyError:
            return True
        sent = send(session, Path(item["transcript_path"]), log, final=item["final"])
        with pending.transact():
            current = pending.pop(session, None)
            if current is not None and (not sent or current["stamp"] != item["stamp"]):
                pending[session] = current
        if not sent:
            return False
        if len(pending):
            time.sleep(PACE)
    return False


def send(session: str, transcript: Path, log: logging.LoggerAdapter, *, final: bool) -> bool:
    payload = {"session_id": session, "transcript_path": str(transcript), "hook_event_name": "SessionEnd" if final else "Stop"}
    try:
        result = subprocess.run(
            [sys.executable, str(background.HOOK), "trace"],
            input=json.dumps(payload),
            text=True,
            env={**os.environ, **TUNING, "CC_LANGFUSE_TRACE_SEED": session, "PYTHONUTF8": "1"},
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            timeout=TIMEOUT,
            creationflags=background.HIDDEN,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        log.info("content failed=%s", type(error).__name__)
        return False
    log.info("content exit=%d final=%s", result.returncode, final)
    return result.returncode == 0


def trace() -> int:
    exports = watch()
    upstream.flush_and_shutdown_langfuse_client = flush
    upstream.build_session_history = lambda *arguments: None
    upstream.emit_turn_observations = delta(upstream.emit_turn_observations)
    states = upstream.load_hook_state()
    code = upstream.main()
    if all(exports):
        return code
    upstream.save_hook_state(states)
    sender.fail()
    return 1


def delta(emit: Callable[..., Any]) -> Callable[..., Any]:
    def call(*arguments: Any, **keywords: Any) -> Any:
        return emit(*arguments, **keywords | {"history_prefix": None})

    return call


def watch() -> list[bool]:
    from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
    from opentelemetry.sdk.trace.export import SpanExportResult

    exports: list[bool] = []
    export = OTLPSpanExporter.export

    def record(exporter: OTLPSpanExporter, spans: object) -> SpanExportResult:
        result = SpanExportResult.FAILURE
        try:
            result = export(exporter, spans)
        finally:
            exports.append(result is SpanExportResult.SUCCESS)
        return result

    OTLPSpanExporter.export = record
    return exports


def flush(langfuse: object) -> None:
    if langfuse is None:
        return
    with contextlib.suppress(Exception):
        langfuse.flush()
    langfuse.shutdown()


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
