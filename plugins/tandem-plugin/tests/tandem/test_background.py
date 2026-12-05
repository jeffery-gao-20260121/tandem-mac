import io
import json
import sys
import time

import pytest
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

    monkeypatch.setattr(background, "HIDDEN", 0x8000000)
    monkeypatch.setattr(background, "BREAKAWAY", 0x1000000)
    monkeypatch.setattr(background.subprocess, "Popen", popen)
    assert background.detach("finish", {"session_id": "session-a"}, log) is True
    assert [options["creationflags"] for _, options in calls] == [0x8000000 | 0x1000000, 0x8000000]
    command, options = calls[-1]
    assert command == [sys.executable, str(background.HOOK), "finish"]
    assert background.HOOK.is_file()
    assert options["start_new_session"] is True
    assert json.loads(child.stdin.getvalue()) == {"session_id": "session-a"}
    assert child.closed


def test_detach_reports_a_failure(log, monkeypatch):
    def popen(command, **options):
        raise OSError("no python")

    monkeypatch.setattr(background.subprocess, "Popen", popen)
    assert background.detach("drain", {}, log) is False


@pytest.mark.skipif(sys.platform != "win32", reason="console windows exist on Windows only")
def test_background_processes_have_no_console_window(tmp_path):
    output = tmp_path / "window.txt"
    probe = "import ctypes, pathlib, sys; pathlib.Path(sys.argv[1]).write_text(str(ctypes.windll.kernel32.GetConsoleWindow() or 0))"
    assert background.spawn([sys.executable, "-c", probe, str(output)], {}) is True
    deadline = time.monotonic() + 20
    while not (output.exists() and output.read_text()) and time.monotonic() < deadline:
        time.sleep(0.05)
    assert output.read_text() == "0"


def test_login_signs_in_from_the_background(log, monkeypatch):
    calls = []
    monkeypatch.setattr(background, "spawn", lambda command, payload: calls.append((command, payload)) or True)
    assert background.login(log) is True
    assert calls == [([sys.executable, str(background.LOGIN), "start", "--automatic"], {})]
    assert background.LOGIN.is_file()
