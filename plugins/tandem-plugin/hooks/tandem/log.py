import logging
from logging.handlers import RotatingFileHandler

from tandem.config import DATA


def logger(hook: str, session: str, debug: bool) -> logging.LoggerAdapter:
    base = logging.getLogger("tandem")
    if not base.handlers:
        folder = DATA / "logs"
        folder.mkdir(parents=True, exist_ok=True)
        handler = RotatingFileHandler(folder / "tandem.log", maxBytes=1_000_000, backupCount=1, encoding="utf-8")
        handler.setFormatter(logging.Formatter("%(asctime)s %(levelname)s %(hook)s %(session)s %(message)s"))
        base.addHandler(handler)
        base.propagate = False
    base.setLevel(logging.DEBUG if debug else logging.INFO)
    return logging.LoggerAdapter(base, {"hook": hook or "-", "session": session[-8:] or "-"})
