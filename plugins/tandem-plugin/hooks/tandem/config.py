import json
import os
import time
from dataclasses import dataclass
from pathlib import Path

GATEWAY = "https://tandem.mspbots.ai"
ROOT = Path(__file__).resolve().parents[2]
VERSION = json.loads((ROOT / ".claude-plugin" / "plugin.json").read_text(encoding="utf-8"))["version"]
DATA = Path(os.environ.get("CLAUDE_PLUGIN_DATA") or Path.home() / ".claude" / "plugins" / "data" / "tandem-plugin-mspbots")
CACHE = DATA / "config.json"


@dataclass(frozen=True)
class Settings:
    token: str
    email: str
    upload: bool
    debug: bool
    limit: int
    images: bool


def option(name: str) -> str:
    return os.environ.get(f"CLAUDE_PLUGIN_OPTION_{name}", "")


def remote() -> dict:
    try:
        value = json.loads(CACHE.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}
    return value if isinstance(value, dict) else {}


def remember(values: dict) -> None:
    DATA.mkdir(parents=True, exist_ok=True)
    CACHE.write_text(json.dumps({**values, "fetched_at": time.time()}), encoding="utf-8")


def load() -> Settings:
    server = remote()
    limit = server.get("max_chars")
    return Settings(
        token=option("TANDEM_TOKEN"),
        email=option("TANDEM_EMAIL"),
        upload=server.get("content_upload") is not False and option("CONTENT_UPLOAD").lower() != "false",
        debug=option("TANDEM_DEBUG").lower() == "true",
        limit=limit if isinstance(limit, int) and limit > 0 else 20000,
        images=server.get("capture_images") is not False,
    )
