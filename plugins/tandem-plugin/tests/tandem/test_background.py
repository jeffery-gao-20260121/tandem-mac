import io
import json
import sys

from tandem import background


class Child:
    def __init__(self):
        self.stdin = io.StringIO()
        self.stdin.close = lambda: setattr(self, "closed", True)


def test_detach_outlives_the_hook(log, monkeypatch):
    calls = []
    child = Child()

    def popen(command, **options):
        calls.append((command, options))
        if options["creationflags"] & 0x1000000:
            raise PermissionError("breakaway is not allowed")
        return child

    monkeypatch.setattr(background, "DETACHED", 0x8 | 0x200)
    monkeypatch.setattr(background, "BREAKAWAY", 0x1000000)
    monkeypatch.setattr(background.subprocess, "Popen", popen)
    assert background.detach("finish", {"session_id": "session-a"}, log) is True
    assert [options["creationflags"] for _, options in calls] == [0x8 | 0x200 | 0x1000000, 0x8 | 0x200]
    command, options = calls[-1]
    assert command == [sys.executable, str(background.HOOK), "finish"]
    assert options["start_new_session"] is True
    assert json.loads(child.stdin.getvalue()) == {"session_id": "session-a"}
    assert child.closed


def test_detach_reports_a_failure(log, monkeypatch):
    def popen(command, **options):
        raise OSError("no python")

    monkeypatch.setattr(background.subprocess, "Popen", popen)
    assert background.detach("content", {}, log) is False
