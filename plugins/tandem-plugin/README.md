# tandem-plugin

A Claude Code plugin that reports usage stats and conversation traces to Tandem and adds three local commands. It is a fork of the [Langfuse Claude Code observability plugin](https://github.com/langfuse/Claude-Observability-Plugin) v1.2.2 (MIT).

The organization installs it for everyone as a required plugin in the claude.ai organization settings, which sync it from the marketplace at the root of this repository. uv must be on PATH. Each employee runs `/tandem-login` once to link the plugin to their Tandem account.

## Signing in

`/tandem-login` uses the device authorization of RFC 8628. It runs `scripts/login.py start`, which asks Tandem for a code and shows a verification link, and then `scripts/login.py wait`, which polls until the employee approves the code on that page; each `wait` returns after about 90 seconds and Claude runs it again while it reports `pending`. The token and the email are then written into the plugin options in the scope the plugin is installed in (`claude plugin list` tells it; `--scope user|project|local` sets it when it cannot tell).

The option `TANDEM_URL` is the address of Tandem, `https://tandem.mspbots.ai` unless set; the hooks, the content upload and `login.py` all use it. To test against a local Tandem, install with `--config TANDEM_URL=http://localhost:3300`.

The hooks, the events, the modules in `hooks/tandem` and the commands are described in [docs/layers/端侧层.md](../../docs/layers/端侧层.md), the files the plugin keeps on the computer in [docs/layers/数据层.md](../../docs/layers/数据层.md#员工电脑上的数据).

## What is sent

- **Usage stats**: an event per turn (times, prompt length, tokens per model, tool calls, subagents, interruptions) and an event when a session starts and when it ends.
- **Labels** on every usage stats event, only those that have a value:
  - `repository`: the git remote of the working directory (`origin`, otherwise the first remote) as `host/path`, without the scheme, credentials, port and `.git`, for example `github.com/mspbots/tandem`. Remotes without a host, such as local paths, give none.
  - `folder`: the last segment of the working directory, `(home)` for the home directory.
  - `project`: the Tandem project from `.tandem.json`, see [Pinning a repository to a project](#pinning-a-repository-to-a-project).
- **Conversations**: the prompts, answers, thinking, tool inputs and results and images of each turn, unless "Upload conversations" is off in the plugin options or Tandem turns uploads off. Each field is cut at the length Tandem sets, 20,000 characters unless the organization changes it; 0 means fields are not cut.
- **Earlier sessions**: the first time a token is used on a computer, the sessions of the last 30 days in the `projects` folder of the Claude Code configuration (`CLAUDE_CONFIG_DIR`, otherwise `~/.claude`) are sent as well, as usage stats and, when uploads are on, conversations. They go out in the background over the next session starts, at most 500 events each time.

## Pinning a repository to a project

To count a repository's sessions toward a Tandem project, commit a `.tandem.json` at the root of the repository:

```json
{"project": "<project slug>"}
```

The plugin uses the nearest `.tandem.json` from the working directory up, so the project applies in every subfolder, and a `.tandem.json` in a subfolder overrides it there. If the nearest file cannot be read or has no valid `project`, sessions there carry no project.

## Tests

```
uv run --group dev pytest tests/tandem
uv run --group dev pytest
```

The first command runs the wrapper tests, the second adds the upstream tests. The upstream tests assume POSIX: on Windows, seven of them fail because of `HOME`, `fcntl` locks and the log encoding. Run the full suite on Linux.

## Merging upstream

1. Copy `hooks/langfuse_hook.py`, `tests/conftest.py`, `tests/unit`, `tests/integration` and `tests/fixtures` from the new upstream release.
2. Run the full test suite. The wrapper calls upstream functions by name, so the tests in `tests/tandem` fail if one of them changes.
3. Update the upstream version at the top of this file, of `docs/layers/端侧层.md` and in the sources of the root `README.md`.

## Releasing

Raise `version` in `.claude-plugin/plugin.json` with every release and tag the commit; Claude Code uses the version to detect updates once the claude.ai organization settings have synced the marketplace.

Release the plugin together with Tandem. When a release changes what the plugin and Tandem expect from each other, such as how the plugin signs in or reports, raise the default of `min_plugin_version` in Tandem's registry to the new plugin version in the same release.
