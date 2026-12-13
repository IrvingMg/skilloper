# Server settings live in the database; the Operator's configuration stays in env vars

The model, the **Quota**, the size limits of a **Generation**, the registration mode and how long **Invites** last are **Server settings**: an **Admin** changes them in the app, they're stored in the database and take effect on the next request, with no restart. Their env vars (`GENERATION_MODEL`, `GENERATION_DAILY_QUESTION_QUOTA`, `GENERATION_MAX_QUESTIONS`, `GENERATION_MAX_NOTES_BYTES`, `GENERATION_MAX_INPUT_BYTES`, `REGISTRATION_MODE`, `INVITE_EXPIRY`) are removed, along with `GENERATION_ENABLED`: Generation is available whenever `GENERATION_API_KEY` is set. On Render (ADR 0005) every env change meant a redeploy, and a restart loses running Generations (ADR 0002), so adjusting cost or sign-up was more disruptive than it should be.

The line is drawn by who should be able to change it if an Admin account is stolen. Secrets (`JWT_SECRET`, the API key, database and Redis URLs), the **Provider** (it's tied to the key), security limits (rate limits, `LOGIN_MAX_FAILURES`, token lifetimes) and anything needed before the database opens stay with the **Operator** as env vars. A stolen Admin account can already create Invites and change Plans, so the settings that move expose nothing new; turning off brute-force protection would. The real limit on spend is the provider's own spend limit in its console, which no bug or stolen account in Skilloper can lift; a Quota of 0 pauses Generation for everyone but Admins.

Each setting starts at a default in code (today's env defaults) and has a range the server checks on save. The server keeps the settings in memory and refreshes them on save, which is correct only while there is one instance; running several would need them read from the database or invalidated across instances.

## Considered Options

- **Env vars only first-start values, like the Admin vars in ADR 0004**: the value in `.env` would look like it's in force long after an Admin changed it in the app.
- **Env vars as ceilings the Operator sets**: protects against an Admin the Operator doesn't trust, but on this server they are the same person, and it doubles every setting.
- **Env var wins and locks the field in the UI**: two places to look for the real value, the confusion ADR 0004 removed.
- **An on/off switch for Generation in Server settings**: the provider's spend limit, a Quota of 0 or removing the key already cover it; the only loss is that a paused server says the Quota is used up rather than that Generation is off.
- **Rate limits and token lifetimes as Server settings too**: one more thing a stolen Admin account could switch off.
