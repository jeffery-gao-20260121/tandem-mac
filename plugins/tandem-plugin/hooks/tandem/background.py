import json
import logging
import subprocess
import sys

from tandem import config

HOOK = config.ROOT / "hooks" / "tandem_hook.py"
LOGIN = config.ROOT / "scripts" / "login.py"
HIDDEN = getattr(subprocess, "CREATE_NO_WINDOW", 0)
BREAKAWAY = getattr(subprocess, "CREATE_BREAKAWAY_FROM_JOB", 0)


def spawn(command: list[str], payload: dict) -> bool:
    for flags in dict.fromkeys((HIDDEN | BREAKAWAY, HIDDEN)):
        try:
            child = subprocess.Popen(
                command,
                stdin=subprocess.PIPE,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
                text=True,
                creationflags=flags,
                start_new_session=True,
            )
        except OSError:
            continue
        child.stdin.write(json.dumps(payload))
        child.stdin.close()
        return True
    return False


def detach(command: str, payload: dict, log: logging.LoggerAdapter) -> bool:
    detached = spawn([sys.executable, str(HOOK), command], payload)
    log.info("%s %s", command, "detached" if detached else "failed to detach")
    return detached


def login(log: logging.LoggerAdapter) -> bool:
    started = spawn([sys.executable, str(LOGIN), "start", "--automatic"], {})
    log.info("login %s", "started" if started else "failed to start")
    return started
