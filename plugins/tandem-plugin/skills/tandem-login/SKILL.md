---
name: tandem-login
description: Sign in to Tandem with a device code: the user approves this computer on the verification page, and the personal token it gets is written into the plugin config. Use the first time Tandem is used, when Tandem reports an invalid token, or when the user says "log in to Tandem", "tandem login" or "Tandem is not reporting".
allowed-tools: Bash(uv run:*), PowerShell(uv run:*)
---

# Sign in to Tandem

1. Ask Tandem for a code:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py" start
   ```

2. Ask the user to open `verification_uri_complete` from the output in a browser, sign in, check that the page shows the code `user_code`, and approve it within 10 minutes. Never ask for a token or a password.
3. Wait for the approval:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py" wait
   ```

   It returns after about 90 seconds at most. While the output has `pending` set to true, run the same command again.
4. Answer from the JSON output:
   - `ok` is true: tell the user they are signed in as `email` and that, after a restart of Claude Code, their usage is reported automatically, starting with the sessions of the last 30 days on this computer, which are sent in the background;
   - `ok` is false: pass on `error`. When it asks where the plugin is installed, ask the user whether it is installed for the user, the project or locally, and run both commands again with `--scope user`, `--scope project` or `--scope local`.
