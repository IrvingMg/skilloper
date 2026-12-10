# Spec: Admin bootstrap, recovery and file secrets

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [ADR 0004](../adr/0004-admin-env-vars-only-create-the-first-admin.md), [Abuse and cost protection](abuse-and-cost-protection.md), [Password rules](password-rules.md)

## Problem Statement

The **Operator** must set `ADMIN_USERNAME` and `ADMIN_PASSWORD` on every start, but the server uses the password only once, to create the **Admin** the first time. After that:

- The env var is a stale secret that stays in `.env`, deploy config and `docker inspect` for as long as the server runs, even after the Admin changes the password in the app.
- Changing it does nothing, so a forgotten Admin password can only be fixed by editing the database by hand.
- Changing `ADMIN_USERNAME` creates a second Admin and leaves the old one as Admin.
- If `ADMIN_USERNAME` matches an existing normal user, that user silently becomes an Admin. With open signup, anyone who registers the name before the Operator's first start takes over the server.

The other secrets (`JWT_SECRET`, `GENERATION_API_KEY`, and the database and Redis URLs, which can hold passwords) can only be given as env vars. Those leak through `docker inspect`, `/proc/<pid>/environ`, crash reports and CI logs, and the Operator can't use Docker or Kubernetes secrets, which mount secrets as files.

## Solution

**Bootstrap only.** The Admin env vars are read only while no Admin exists. On that start they create the first Admin. Once an Admin exists, the server ignores them and warns if they are still set. If the username already belongs to a normal user, the server refuses to start.

**Recovery on the host.** A new subcommand, `skilloper-api reset-password <username>`, lets the Operator set a new password for any user from the host. It ends that user's sessions.

**File secrets.** Each secret can also be given as a path to a file through a `_FILE` variable, for example `JWT_SECRET_FILE=/run/secrets/jwt_secret`.

## User Stories

### Bootstrap

1. As the Operator starting a new server, I want the first Admin created from `ADMIN_USERNAME` and `ADMIN_PASSWORD`, so that I can log in and create **Invites**.
2. As the Operator starting a new server, I want to give the Admin password as a file with `ADMIN_PASSWORD_FILE`, so that it never sits in an env var.
3. As the Operator starting a new server, I want the Admin's password stored only as a hash, so that the database never holds it in plain text.
4. As the Operator starting a new server, I want it to refuse to start, with a message naming the missing variable, if no Admin exists and the Admin vars are missing, so that I never end up with a server nobody can manage.
5. As the Operator starting a new server, I want it to refuse to start, with the rule that was broken, if the Admin username or password is invalid, so that I can fix it straight away.
6. As the Operator, I want the server to refuse to start when no Admin exists and `ADMIN_USERNAME` belongs to a normal user, so that nobody becomes Admin by registering the name first.
7. As a normal user whose username matches `ADMIN_USERNAME`, I want my account left as it is, so that I'm never given Admin rights I didn't ask for and my sessions aren't ended.
8. As the Operator, I want the server to start without the Admin vars once an Admin exists, so that I can remove the password from my config.
9. As the Operator, I want a warning logged on start when an Admin exists and any of `ADMIN_USERNAME`, `ADMIN_PASSWORD` or `ADMIN_PASSWORD_FILE` is still set, naming those vars and saying they are ignored and should be removed, so that I don't keep a secret around by mistake.
10. As the Operator, I want that warning never to include the values, so that the secret doesn't end up in my logs.
11. As the Operator, I want changing `ADMIN_USERNAME` after the first start to change nothing, so that I don't create extra Admins by accident.
12. As the Operator, I want changing `ADMIN_PASSWORD` after the first start to change nothing, so that restarting never undoes a password the Admin set in the app.
13. As the Admin, I want the password I set in the app to keep working after every restart, so that the server config never overrides it.
14. As the Operator upgrading an existing server, I want it to start as before without any config change, so that the upgrade is safe, and then to see the warning telling me to remove the Admin vars.

### Recovery

15. As the Operator, I want to run `skilloper-api reset-password <username>` on the host to set a new password for any user, so that a forgotten password, the Admin's included, doesn't mean editing the database.
16. As the Operator running in Docker, I want to run the same command with `docker exec`, so that I don't need any other tool on the host.
17. As the Operator, I want the command to ask for the new password twice without showing it, so that it never appears on screen, in shell history or in `ps`.
18. As the Operator, I want the command to accept no password as an argument or flag, so that I can't leak it into shell history by mistake.
19. As the Operator scripting a reset, I want the command to read the password from stdin when it isn't run in a terminal, so that I can pipe it from a secrets tool.
20. As the Operator, I want the command to apply the same password rules as the app, so that a reset can't set a weaker password than a user could.
21. As the Operator, I want the username matched the same way login matches it, so that `Admin_User` and `admin_user` reach the same account.
22. As the user whose password was reset, I want all my sessions ended at once, even while the server is running, so that whoever knew the old password is logged out.
23. As the user whose password was reset, I want to log in with the new password straight away, without the server being restarted.
24. As the Operator, I want the command to need only the database settings, so that I can run it without the rest of the server's config, such as `JWT_SECRET` or the generation settings.
25. As the Operator, I want the command to use the same database settings as the server, `_FILE` versions included, so that it reaches the same database.
26. As the Operator, I want the command not to change the database schema or create an Admin, so that running it can't have side effects beyond the reset.
27. As the Operator, I want a clear error and a non-zero exit when the user doesn't exist, the two passwords differ or the password breaks the rules, so that scripts can tell it failed.
28. As the Operator, I want the stored password unchanged when the command fails, so that a failed reset never leaves an account in a broken state.
29. As the Operator, I want a single line on success naming the user and never the password, so that the output is safe to keep in logs.
30. As the Operator, I want running the command with no subcommand to start the server as before, so that existing deploys keep working.

### File secrets

31. As the Operator, I want to give `ADMIN_PASSWORD`, `JWT_SECRET`, `GENERATION_API_KEY`, `DATABASE_URL` and `REDIS_URL` as files with `ADMIN_PASSWORD_FILE`, `JWT_SECRET_FILE`, `GENERATION_API_KEY_FILE`, `DATABASE_URL_FILE` and `REDIS_URL_FILE`, so that I can use Docker or Kubernetes secrets instead of env vars.
32. As the Operator, I want the server to refuse to start when both a variable and its `_FILE` version are set, naming the variable, so that a config mistake doesn't go unnoticed.
33. As the Operator, I want a trailing newline in a secret file ignored, so that files written by editors or `echo` work.
34. As the Operator, I want any other whitespace in a secret file kept, so that a secret that really contains spaces isn't changed.
35. As the Operator, I want the server to refuse to start when a secret file is missing, unreadable or empty, naming the variable and the path but never the file's contents, so that I can fix it without the secret leaking into logs.
36. As the Operator, I want each secret checked the same way whether it came from a variable or a file (for example `JWT_SECRET` at least 32 characters), so that files aren't a way around the checks.
37. As the Operator, I want `TLS_CERT_FILE` and `TLS_KEY_FILE` to keep meaning paths to my certificate and key, so that my TLS setup doesn't change.

## Implementation Decisions

### Bootstrap

- Database setup, which runs on every start after migrations, decides what to do by **counting Admins**, not by looking up `ADMIN_USERNAME`:
  - One or more Admins: create nothing and change nothing. If any Admin var is set, log one warning naming the vars, never their values.
  - No Admin: the Admin username and password are required and checked against the existing rules. If the username is taken, stop with an error. Otherwise create the Admin with the password hashed at the existing bcrypt cost.
- The code that makes an existing user an Admin, and ends their sessions while doing so, is removed.
- Config loading stops requiring `ADMIN_USERNAME` and `ADMIN_PASSWORD`; they become optional config fields. Requiring them moves into database setup, which is the only place that knows whether an Admin exists.
- Errors: the existing invalid-username and invalid-password errors stay. Add one for "Admin vars missing while no Admin exists" and one for "Admin username belongs to an existing user". These are startup errors, never returned by the API.
- Admins still can't delete their own account, and nothing in the app removes Admin rights, so the number of Admins can't drop to zero through the app.

### `reset-password` subcommand

- The server binary checks its first argument. `reset-password` runs the command and exits; no argument starts the server as today; anything else prints a short usage line and exits with an error. No CLI framework is added.
- The command loads **only the database part of the config**. Config loading is split so that part can be loaded on its own, with the same variables, defaults and `_FILE` handling as the server.
- It opens the database without migrations and without Admin bootstrap.
- It takes exactly one argument, the username, normalized the same way as at login. There is no password flag.
- In a terminal it prompts twice with echo off (via `golang.org/x/term`) and refuses if the two differ. Otherwise it reads one line from stdin and removes the trailing newline.
- It checks the password with the same rule check the API uses for new passwords. Then it sets the new hash and the "sessions invalidated at" time **in one update**.
- Sessions end at once because the auth service checks every access token against "sessions invalidated at" in the database, and every refresh token on refresh. That holds even with the server running in another process.
- Checking, hashing and updating are shared with the auth service's password change rather than copied. The command adds only argument handling and reading the password.
- The command's core is one function taking the database settings, the username, an input, an output and whether the input is a terminal, and returning an error. The entry point only wires `os.Args`, stdin, stdout and the terminal check to it. That function is the test seam.
- Exit code 0 on success, 1 on any error. On success, one line naming the user.
- **Known limit:** failed-login blocks live in the running server's rate-limit store (memory or Redis), and the command doesn't touch them. They only cover one IP for that username and expire within 15 minutes, so this is documented, not solved.

### File secrets

- The config module gets one helper that reads a secret from either `X` or `X_FILE`:
  - both set: error naming both
  - only `X_FILE` set: read the file, remove one trailing `\n` or `\r\n`, error if the read fails or the result is empty
  - otherwise: the value of `X`
- Errors name the variable and, for a read failure, the path, never the contents. Config loading turns them into a failed start, as it does with missing required variables today.
- It's used for an explicit list only: `ADMIN_PASSWORD`, `JWT_SECRET`, `GENERATION_API_KEY`, `DATABASE_URL`, `REDIS_URL`. It's not a rule for every variable ending in `_FILE`, because `TLS_CERT_FILE` and `TLS_KEY_FILE` already mean paths to a certificate and key.
- The existing checks on each value apply whichever source it came from.

### Documentation

- API README (the single source for configuration):
  - `ADMIN_USERNAME` and `ADMIN_PASSWORD` become "required on first start only", with the warning explained.
  - Add the five `_FILE` variables.
  - Add a "Reset a password" section covering the command, the `docker exec` form, and the note about failed-login blocks.
- `.env.example`: mark the Admin vars as first start only, and say to remove them afterwards in production.
- The env var section of the project's Claude instructions: same change.
- The API reference needs no change, because no endpoint changes.

### Delivery order

Each step is shippable on its own and committed with its tests:

1. File secrets.
2. Bootstrap only, the warning, and refusing when the username is taken.
3. The `reset-password` subcommand.

## Testing Decisions

- Good tests check behaviour seen from outside: whether the server starts, who can log in, what a token does afterwards. They don't check which functions ran or what the database rows look like, except where the row *is* the outcome (for example "no second Admin exists").
- **Seam A (existing, main): the API router over HTTP**, using the existing test harness, which builds the real server over a fresh SQLite file per test and can restart over the same file.
  - New harness option: don't add the test Admin up front, so bootstrap itself runs.
  - No Admin, valid vars: the server starts and the Admin can log in with `POST /sessions` and reach an Admin-only endpoint.
  - No Admin, vars missing or invalid: building the server fails with the matching error.
  - No Admin, username taken by a normal user (added before the server starts): building fails, and the user can log in afterwards and still isn't an Admin.
  - Admin exists, vars missing: the server starts.
  - Admin exists, then restart with a different `ADMIN_USERNAME` and `ADMIN_PASSWORD`: only the original Admin exists, the old password still works, the new one doesn't, and the warning is logged (checked with zap's observer core in place of the harness's no-op logger).
  - Prior art: the harness's existing restart tests and the existing auth tests.
- **Config tests (existing): file secrets.** Use `t.Setenv` and files in `t.TempDir()` for: plain var, file, both set, missing file, empty file, `\n` and `\r\n` removed, other whitespace kept. Add one case per listed secret showing its `_FILE` version is read, and one showing `TLS_KEY_FILE` is still a path. Prior art: the existing config tests.
- **New thin seam: the `reset-password` function.** Start a test server, run the function against the same SQLite file with a fake input in "not a terminal" mode, then check through Seam A:
  - success: the old password fails at `POST /sessions`, the new one works, a token issued before the reset is refused, and the output names the user without the password
  - unknown user, a password breaking the rules, and (in terminal mode, with fake input) two different passwords: an error each time, and the old password still works
  - the username in different case resets the same account
- Not tested automatically: the entry point reading `os.Args`, and echo being off at the real terminal prompt.

## Out of Scope

- MFA for Admins. It's planned and will get its own spec later.
- Commands to make or remove Admins, or to rename one. Add them when they're needed.
- Clearing failed-login blocks from the command.
- `_FILE` versions of settings that aren't secrets.
- Changing the password rules themselves (see [Password rules](password-rules.md)).
- A first-run setup screen in the app, or a one-time setup token. See ADR 0004 for why those were rejected.

## Further Notes

- After upgrading, existing servers already have an Admin, so they start without the Admin vars, and the Operator should remove them.
- An Operator who has lost access to every Admin account can reset any Admin's password with the command, so there's no lock-out case left.
- The ADR records why the env vars only create the first Admin. This spec is how.
