---
name: tandem-login
description: Sign in to Tandem by exchanging an install code from the Tandem website for a personal token, which is written into the plugin config. Use the first time Tandem is used, when Tandem reports an invalid token, or when the user says "log in to Tandem", "tandem login" or "Tandem is not reporting".
allowed-tools: Bash(uv run:*)
---

# Sign in to Tandem

1. Get the address of the "My plugin" page on the Tandem website:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py"
   ```

2. Ask the user to open `page` from the output in a browser, click "Get install code" and send back the 8-character code shown on the page (like `K7QX-2M9P`). Ask only for the install code, never for a token or a password.
3. With the install code, run:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py" --code <install code>
   ```

4. Answer from the JSON output:
   - `ok` is true: tell the user they are signed in as `email` and that, after a restart of Claude Code, their usage is reported automatically, starting with the sessions of the last 30 days on this computer, which are sent in the background;
   - `ok` is false: pass on `error`, and ask for a new install code when the error says so.
