import math
import tomllib
from collections import Counter
from collections.abc import Iterable, Iterator
from dataclasses import dataclass
from functools import cache
from pathlib import Path
from typing import Any

import regex

FOLDER = Path(__file__).parent
SOURCES = (FOLDER / "gitleaks" / "gitleaks.toml", FOLDER / "redaction.toml")
FLAGS = regex.V1 | regex.ASCII
TIMEOUT = 10


@dataclass(frozen=True)
class Allowlist:
    target: str
    every: bool
    patterns: tuple[regex.Pattern, ...]
    stopwords: tuple[str, ...]

    def allows(self, secret: str, match: str, line: str) -> bool:
        target = {"match": match, "line": line}.get(self.target, secret)
        checks = []
        if self.patterns:
            checks.append(any(pattern.search(target) for pattern in self.patterns))
        if self.stopwords:
            lower = secret.lower()
            checks.append(any(word in lower for word in self.stopwords))
        return all(checks) if self.every else any(checks)


@dataclass(frozen=True, eq=False)
class Rule:
    name: str
    pattern: regex.Pattern
    group: int
    entropy: float
    allowlists: tuple[Allowlist, ...]

    def find(self, text: str) -> Iterator[tuple[int, int, str]]:
        for match in self.pattern.finditer(text, timeout=TIMEOUT):
            start, end = match.span(self.group or next((index for index, value in enumerate(match.groups(), 1) if value), 0))
            secret = text[start:end]
            if self.entropy and entropy(secret) <= self.entropy:
                continue
            context = line(text, *match.span())
            if not any(allowlist.allows(secret, match[0], context) for allowlist in self.allowlists):
                yield start, end, self.name


def redact(*, data: Any, **_: Any) -> Any:
    if isinstance(data, str):
        return scrub(data)
    if isinstance(data, dict):
        return {key: redact(data=value) for key, value in data.items()}
    if isinstance(data, list | tuple):
        return [redact(data=value) for value in data]
    return data


def scrub(text: str) -> str:
    lower = text.lower()
    rules = {rule for keyword, group in keywords().items() if keyword in lower for rule in group}
    parts: list[str] = []
    position = 0
    for start, end, name in sorted(span for rule in rules for span in rule.find(text)):
        if start >= position:
            parts += [text[position:start], f"[REDACTED:{name}]"]
        position = max(position, end)
    return "".join(parts) + text[position:]


@cache
def keywords() -> dict[str, list[Rule]]:
    gitleaks, own = (tomllib.loads(path.read_text(encoding="utf-8")) for path in SOURCES)
    shared = allowlists([gitleaks["allowlist"]])
    index: dict[str, list[Rule]] = {}
    for entry in gitleaks["rules"] + own["rules"]:
        if "regex" not in entry:
            continue
        rule = Rule(entry["id"], compiled(entry["regex"]), entry.get("secretGroup", 0), entry.get("entropy", 0), shared + allowlists(entry.get("allowlists", ())))
        for keyword in entry.get("keywords") or [""]:
            index.setdefault(keyword.lower(), []).append(rule)
    return index


def allowlists(entries: Iterable[dict[str, Any]]) -> tuple[Allowlist, ...]:
    return tuple(
        Allowlist(
            entry.get("regexTarget", "secret"),
            entry.get("condition") == "AND",
            tuple(map(compiled, entry.get("regexes", ()))),
            tuple(word.lower() for word in entry.get("stopwords", ())),
        )
        for entry in entries
        if usable(entry)
    )


def usable(entry: dict[str, Any]) -> bool:
    if entry.get("condition") == "AND" and (entry.get("paths") or entry.get("commits")):
        return False
    return bool(entry.get("regexes") or entry.get("stopwords"))


def compiled(source: str) -> regex.Pattern:
    return regex.compile(regex.sub(r"\\(.)", lambda match: r"\Z" if match[1] == "z" else match[0], source, flags=regex.S), FLAGS)


def line(text: str, start: int, end: int) -> str:
    stop = text.find("\n", end - 1)
    return text[text.rfind("\n", 0, start) + 1 : stop if stop >= 0 else len(text)]


def entropy(text: str) -> float:
    return -sum(count / len(text) * math.log2(count / len(text)) for count in Counter(text).values())
