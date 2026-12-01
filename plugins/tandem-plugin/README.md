# tandem-plugin

A Claude Code plugin that reports usage stats and conversation traces to Tandem and adds three local commands. It is a fork of the [Langfuse Claude Code observability plugin](https://github.com/langfuse/Claude-Observability-Plugin) v1.2.2 (MIT).

The organization installs it for everyone as a required plugin in the claude.ai organization settings, which sync it from the marketplace at the root of this repository. uv must be on PATH. Each employee runs `/tandem-login` once to link the plugin to their Tandem account.

## How it works

`hooks/hooks.json` runs `hooks/tandem_hook.py` with uv on SessionStart, Stop and SessionEnd. The hook does nothing until `/tandem-login` has written a personal token.

- **Stats**: turn and session events are posted to the gateway at `/v1/events`. Turns are cut the same way as upstream; a turn is reported once the next prompt closes it, once its background agents have finished, or when the session ends.
- **Conversations**: `hooks/langfuse_hook.py` is the upstream hook, unchanged. The wrapper runs it in a child process with its Langfuse settings pointed at the gateway (`/lf`, the personal token as the secret key) and the session id as the trace seed, so the trace id of each turn is `sha256("<session_id>:<turn>")[:32]` and matches the `event_id` of its stats event. When uploads are off, the upstream progress is moved past the skipped turns.
- **Catching up**: SessionStart finishes earlier sessions that have unsent events, new transcript rows, an end that was cut off, or a last turn left open for more than an hour, sending up to 500 events per run. Turns older than 30 days are dropped.

| Module in `hooks/tandem` | Job |
|---|---|
| config | userConfig options and the cached server switches |
| progress | per-session progress files and file locks |
| stats | turn and session events |
| content | the conversation channel, one upstream run at a time per computer |
| sender | requests to the gateway, batching and retries |
| flow | what each hook does |
| log | the local log |

The skills `tandem-login`, `tandem-weekly` and `tandem-find` run the scripts in `scripts/`.

## Data

Everything lives in `${CLAUDE_PLUGIN_DATA}`:

| Path | Content |
|---|---|
| `state/` | one progress file per session, and the locks |
| `langfuse/` | the upstream state and log |
| `outbox/` | weekly reports waiting to be sent |
| `index/sessions.db` | the search index of `/tandem-find` |
| `logs/tandem.log` | the wrapper log, 1 MB, one backup |
| `config.json` | the server switches from `/v1/config` |
| `halt` | written when the gateway rejects the token; sending resumes with a new token or the next accepted request |

## Tests

```
uv run --group dev pytest tests/tandem
uv run --group dev pytest
```

The first command runs the wrapper tests, the second adds the upstream tests. The upstream tests assume POSIX: on Windows, seven of them fail because of `HOME`, `fcntl` locks and the log encoding. Run the full suite on Linux.

## Merging upstream

1. Copy `hooks/langfuse_hook.py`, `tests/conftest.py`, `tests/unit`, `tests/integration` and `tests/fixtures` from the new upstream release.
2. Run the full test suite. The wrapper calls upstream functions by name, so the tests in `tests/tandem` fail if one of them changes.
3. Update the upstream version at the top of this file.

## Releasing

Raise `version` in `.claude-plugin/plugin.json` with every release and tag the commit; Claude Code uses the version to detect updates once the claude.ai organization settings have synced the marketplace.
