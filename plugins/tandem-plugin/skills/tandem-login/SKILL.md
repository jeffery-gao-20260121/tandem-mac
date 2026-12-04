---
name: tandem-login
description: Sign in to Tandem: by default a browser opens the sign-in page and the plugin is connected once the user signs in; with a user code instead when the user asks for it or this computer has no browser. The personal token it gets is written into the plugin config. Use the first time Tandem is used, when Tandem reports an invalid token, or when the user says "log in to Tandem", "tandem login" or "Tandem is not reporting".
allowed-tools: Bash(uv run:*), PowerShell(uv run:*)
---

# Sign in to Tandem

1. Start the sign-in; add `--code` when the user asks to sign in with a code:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py" start
   ```

2. Tell the user what to do, depending on `mode` in the output:
   - `browser`: a browser window opens the sign-in page (`opened` is false when it could not); the user signs in there and the plugin is connected without anything to approve. Show `url` as well, so the user can open it in a browser on this computer if no window appeared.
   - `device`: ask the user to open `verification_uri_complete` in a browser on any device, sign in, check that the page shows the code `user_code`, and approve it within 10 minutes.

   Never ask for a token or a password.
3. Wait for the sign-in:

   ```
   uv run --quiet --script "<skill base directory>/../../scripts/login.py" wait
   ```

   It returns after about 90 seconds at most. While the output has `pending` set to true, run the same command again. If the user reports that the sign-in page showed an error, or cannot use a browser on this computer, start again with `--code`.
4. Answer from the JSON output:
   - `ok` is true: tell the user they are signed in as `email` and that, after a restart of Claude Code, their usage is reported automatically, starting with the sessions of the last 30 days on this computer, which are sent in the background;
   - `ok` is false: pass on `error`. When it asks where the plugin is installed, ask the user whether it is installed for the user, the project or locally, and run both commands again with `--scope user`, `--scope project` or `--scope local`.
