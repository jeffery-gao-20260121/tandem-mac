import json
import logging
import subprocess
import sys
from pathlib import Path

HOOK = Path(__file__).resolve().parents[1] / "tandem_hook.py"
DETACHED = getattr(subprocess, "DETACHED_PROCESS", 0) | getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0)
BREAKAWAY = getattr(subprocess, "CREATE_BREAKAWAY_FROM_JOB", 0)


def detach(command: str, payload: dict, log: logging.LoggerAdapter) -> bool:
    for flags in dict.fromkeys((DETACHED | BREAKAWAY, DETACHED)):
        try:
            child = subprocess.Popen(
                [sys.executable, str(HOOK), command],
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
        log.info("%s detached", command)
        return True
    log.info("%s failed to detach", command)
    return False
