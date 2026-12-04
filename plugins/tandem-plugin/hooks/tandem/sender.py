import hashlib
import json
import logging
import urllib.error
import urllib.parse
import urllib.request
from typing import Any

from tandem import config
from tandem.config import DATA, VERSION

HALT = DATA / "halt"
OUTBOX = DATA / "outbox"
BATCH = 200
SIZE = 1_000_000


def fingerprint(token: str) -> str:
    return hashlib.sha256(token.encode("utf-8")).hexdigest()


def halted(token: str) -> bool:
    try:
        return HALT.read_text(encoding="utf-8") == fingerprint(token)
    except OSError:
        return False


def request(method: str, path: str, *, token: str = "", body: Any = None, form: dict | None = None, timeout: float = 5, client: str = "") -> tuple[int, dict, str]:
    agent = f"tandem-plugin/{VERSION} claude-code/{client}" if client else f"tandem-plugin/{VERSION}"
    headers = {"Accept": "application/json", "User-Agent": agent}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = None
    if body is not None:
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json"
    if form is not None:
        data = urllib.parse.urlencode(form).encode("utf-8")
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    try:
        with urllib.request.urlopen(urllib.request.Request(config.GATEWAY + path, data=data, headers=headers, method=method), timeout=timeout) as response:
            text = response.read()
            if token:
                HALT.unlink(missing_ok=True)
            return response.status, json.loads(text) if text else {}, response.headers.get("X-Request-Id", "")
    except urllib.error.HTTPError as error:
        if error.code == 401 and token:
            HALT.parent.mkdir(parents=True, exist_ok=True)
            HALT.write_text(fingerprint(token), encoding="utf-8")
        try:
            detail = json.loads(error.read() or b"{}")
        except ValueError:
            detail = {}
        return error.code, detail if isinstance(detail, dict) else {}, error.headers.get("X-Request-Id", "")
    except (urllib.error.URLError, OSError, ValueError):
        return 0, {}, ""


def batches(events: list[dict]) -> list[list[dict]]:
    groups: list[list[dict]] = []
    current: list[dict] = []
    size = 0
    for event in events:
        length = len(json.dumps(event, ensure_ascii=False).encode("utf-8"))
        if current and (len(current) == BATCH or size + length > SIZE):
            groups.append(current)
            current, size = [], 0
        current.append(event)
        size += length
    if current:
        groups.append(current)
    return groups


def post(token: str, batch: list[dict], log: logging.LoggerAdapter, *, client: str) -> bool:
    status, body, request_id = request("POST", "/v1/events", token=token, body={"events": batch}, client=client)
    if status == 413 and len(batch) > 1:
        middle = len(batch) // 2
        return post(token, batch[:middle], log, client=client) and post(token, batch[middle:], log, client=client)
    log.info(
        "events=%d status=%d accepted=%s duplicates=%s rejected=%d request=%s",
        len(batch),
        status,
        body.get("accepted"),
        body.get("duplicates"),
        len(body.get("rejected") or []),
        request_id,
    )
    return status in (200, 400, 413)


def deliver(token: str, events: list[dict], log: logging.LoggerAdapter, *, client: str) -> int:
    sent = 0
    for batch in batches(events):
        if not post(token, batch, log, client=client):
            break
        sent += len(batch)
    return sent


def share(token: str, log: logging.LoggerAdapter) -> None:
    if halted(token):
        return
    for item in sorted(OUTBOX.glob("*.json")):
        try:
            body = json.loads(item.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            item.unlink(missing_ok=True)
            continue
        status, answer, request_id = request("POST", "/v1/shares", token=token, body=body, timeout=10)
        log.info("share week=%s status=%d manager=%s request=%s", body.get("week_start"), status, bool(answer.get("manager")), request_id)
        if status in (200, 400, 409, 413):
            item.unlink(missing_ok=True)
