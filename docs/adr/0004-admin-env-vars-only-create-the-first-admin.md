# Admin env vars only create the first Admin

`ADMIN_USERNAME` and `ADMIN_PASSWORD` (or `ADMIN_PASSWORD_FILE`) are read only while the server has no **Admin**. They create the first one, and from then on the server ignores them and logs a warning if they are still set. A forgotten password is reset by the **Operator** with `skilloper-api reset-password <username>` on the host, not by changing the env var. Before this, both vars were required on every start, yet the password was only used once: after the Admin changed it in the app, a stale secret stayed in `.env`, deploy config and `docker inspect` for good, and changing it did nothing, so a forgotten password could only be fixed by editing the database. Anyone who can run a command on the host can already read the database, so making host access the way to recover adds no new risk, and Grafana, Gitea and Django work the same way.

## Considered Options

- **Overwrite the password from the env var on every start**: the env var stays the real password, so it can never be removed, and changing it in the app is undone at the next restart.
- **A reset flag such as `ADMIN_PASSWORD_RESET=true`**: easy to leave on, and it puts a secret back in config to recover.
- **First visitor creates the Admin in a setup screen**: no secret in config, but whoever reaches the URL first owns the server.
- **Make an existing user with that username an Admin**: what the code did. Dropped because anyone who registers the name before the Operator's first start becomes Admin. The server now refuses to start instead.
