import json
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from types import SimpleNamespace

import pytest

from tandem import config, sender


@pytest.fixture
def gateway(data, monkeypatch):
    state = SimpleNamespace(calls=[], replies=[])

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            self.answer()

        def do_POST(self):
            self.answer()

        def answer(self):
            length = int(self.headers.get("Content-Length") or 0)
            body = json.loads(self.rfile.read(length)) if length else None
            state.calls.append({"method": self.command, "path": self.path, "headers": dict(self.headers), "body": body})
            status, reply = state.replies.pop(0) if state.replies else (200, {})
            payload = json.dumps(reply).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(payload)))
            self.send_header("X-Request-Id", f"request-{len(state.calls)}")
            self.end_headers()
            self.wfile.write(payload)

        def log_message(self, *arguments):
            pass

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    monkeypatch.setenv("NO_PROXY", "*")
    monkeypatch.setattr(config, "GATEWAY", f"http://127.0.0.1:{server.server_port}")
    yield state
    server.shutdown()
    server.server_close()


def events(count: int) -> list[dict]:
    return [{"event_id": f"session-a:{number}"} for number in range(1, count + 1)]


def test_request_returns_status_body_and_request_id(gateway):
    gateway.replies.append((200, {"content_upload": False}))
    assert sender.request("GET", "/v1/config", token="token-1", client="2.1.300") == (200, {"content_upload": False}, "request-1")
    headers = gateway.calls[0]["headers"]
    assert headers["Authorization"] == "Bearer token-1"
    assert headers["User-Agent"] == f"tandem-plugin/{sender.VERSION} claude-code/2.1.300"
    sender.request("GET", "/v1/config", token="token-1")
    assert gateway.calls[1]["headers"]["User-Agent"] == f"tandem-plugin/{sender.VERSION}"


def test_unauthorized_token_halts_until_accepted_again(gateway):
    gateway.replies.append((401, {"error": {"code": "token_revoked", "message": "Revoked"}}))
    status, body, _ = sender.request("POST", "/v1/events", token="token-1", body={"events": []})
    assert (status, body["error"]["code"]) == (401, "token_revoked")
    assert sender.halted("token-1")
    assert not sender.halted("token-2")
    sender.request("GET", "/v1/config", token="token-1")
    assert not sender.halted("token-1")


def test_unreachable_gateway(data, monkeypatch):
    monkeypatch.setenv("NO_PROXY", "*")
    monkeypatch.setattr(config, "GATEWAY", "http://127.0.0.1:9")
    assert sender.request("GET", "/v1/config", token="token-1", timeout=1) == (0, {}, "")


def test_batches_respect_count_and_size(monkeypatch):
    monkeypatch.setattr(sender, "BATCH", 2)
    assert [len(batch) for batch in sender.batches(events(5))] == [2, 2, 1]
    monkeypatch.setattr(sender, "SIZE", 30)
    assert [len(batch) for batch in sender.batches(events(3))] == [1, 1, 1]


def test_too_large_batches_are_split(gateway, log):
    gateway.replies.extend([(413, {}), (200, {"accepted": 2}), (200, {"accepted": 2})])
    assert sender.deliver("token-1", events(4), log, client="2.1.300") == 4
    assert [len(call["body"]["events"]) for call in gateway.calls] == [4, 2, 2]
    assert set(gateway.calls[0]["body"]) == {"events"}


def test_server_errors_stop_delivery(gateway, log, monkeypatch):
    monkeypatch.setattr(sender, "BATCH", 2)
    gateway.replies.extend([(200, {}), (503, {})])
    assert sender.deliver("token-1", events(4), log, client="") == 2


def test_rejected_batches_are_dropped(gateway, log):
    gateway.replies.append((400, {"error": {"code": "invalid_request", "message": "Bad"}}))
    assert sender.deliver("token-1", events(1), log, client="") == 1


def test_share_sends_the_outbox(gateway, log):
    sender.OUTBOX.mkdir(parents=True)
    for week in ("2026-11-23", "2026-11-30"):
        (sender.OUTBOX / f"weekly-{week}.json").write_text(json.dumps({"week_start": week, "content": "Done."}), encoding="utf-8")
    gateway.replies.extend([(503, {}), (200, {"manager": True})])
    sender.share("token-1", log)
    assert [call["path"] for call in gateway.calls] == ["/v1/shares", "/v1/shares"]
    assert [item.name for item in sender.OUTBOX.iterdir()] == ["weekly-2026-11-23.json"]


def test_share_waits_while_halted(gateway, log):
    sender.OUTBOX.mkdir(parents=True)
    (sender.OUTBOX / "weekly-2026-11-30.json").write_text(json.dumps({"week_start": "2026-11-30", "content": "Done."}), encoding="utf-8")
    sender.HALT.parent.mkdir(parents=True, exist_ok=True)
    sender.HALT.write_text(sender.fingerprint("token-1"), encoding="utf-8")
    sender.share("token-1", log)
    assert gateway.calls == []
