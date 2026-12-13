# Spec: Abuse and cost protection

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [Quiz generation from Study Notes](quiz-generation-from-study-notes.md), [ADR 0002](../adr/0002-generations-run-as-in-process-background-jobs.md)

## Problem Statement

Generations are paid for by the operator, so every way a user can make the **Provider** do work without it counting is a way to spend the operator's money. A user can't generate without an admin granting access, so new accounts alone don't cost anything today. But users who have been granted access can spend without limit, and anyone at all can create accounts:

- Failed **Generations** don't count against the **Quota**, but most failures happen after the Provider has replied and been paid. A user can make Generations fail on purpose (for example by asking for nonsense in the focus) and repeat forever.
- The Quota counts questions, not size. Regenerating one question sends the quiz's whole **Study Notes**, every existing question (up to 500) and the question being replaced, and costs 1. Every request allows up to 64,000 output tokens, even for one question.
- Token use is not recorded anywhere, so real spending can't be compared with the bill.
- Two simultaneous requests can both pass the "already pending" and Quota checks on Postgres.
- Anyone can sign up: no invite, no proof they're human. Each signup and login runs a costly password hash, and rate limiting is off unless Redis is configured.
- Rate limits treat every visitor as one IP when the server runs behind a proxy, so one attacker can lock everyone out.
- Five wrong passwords lock the account itself for 15 minutes, so anyone who knows a username, the admin's included, can keep them locked out.
- A quiz can hold 500 questions, and every attempt plays all of them: a 12-hour session.

## Solution

**Generation cost.** A Generation counts against the Quota unless it failed without any reply from the Provider. Each Generation's input is capped; when "generate more" or a regenerate would go over, fewer existing questions are sent. The output token limit scales with the number of questions asked for. Token use is recorded. A spending limit set with the Provider is the backstop for total cost. Creating a Generation locks the user, so parallel requests can't slip through. Quizzes hold at most 100 questions.

**Premium.** Each user has a **Plan**, Free or **Premium**. Generation is the first Premium feature. Admins set each user's Plan and are always Premium themselves. Free users see Generate disabled with a short note; Premium users see it disabled with "Not available right now" while generation is off.

**Closed signup with Invites.** A single setting chooses whether signup needs an **Invite** (the default), is open to anyone, or is closed. Admins create Invites, each setting the new account's Plan. An Invite works once and expires after 48 hours.

**Login protection.** Rate limiting is always on, in memory or in Redis. The real client IP is taken from trusted proxies only. Failed logins lock that IP for that username, not the whole account.

## User Stories

### Generation cost

1. As the operator, I want a Generation to count against the Quota whenever the Provider replied, even if the Generation then failed, so that failures I paid for can't be repeated for free.
2. As a user, I don't want a Generation counted when it failed without any reply from the Provider (network error, Provider outage or overload, server restart), so that problems on the Provider's side don't cost me.
3. As the operator, I want each Generation's input capped in size, so that one request can't cost many times what its question count suggests.
4. As a user generating more questions or regenerating one in a big quiz, I want the request to still work when the quiz is over the input cap, with the least useful existing questions left out, so that big quizzes keep working.
5. As a user, I want a clear refusal when my Study Notes and the question being replaced are over the input cap on their own, so that I know why it can't run.
6. As the operator, I want the Provider's output limit to scale with the number of questions asked for, so that a one-question request can't produce a huge, costly reply.
7. As the operator, I want the input and output token counts of every Generation stored, so that I can see what generation really costs.
8. As a user, I want two Generation requests sent at the same moment to be handled one after the other, so that "only one pending Generation" and the Quota hold even if I double-click.
9. As a user, I want a quiz to hold at most 100 questions, so that a single attempt stays a session I can finish.

### Premium

10. As an admin, I want to set each user's Plan to Free or Premium on the Admin → Users screen, so that I control who can use features that cost money.
11. As an admin, I want to always have every Premium feature whatever my stored Plan, so that I can always use and test them.
12. As a Free user, I want to see the Generate option disabled with a short note that it's a Premium feature, so that I know it exists and why I can't use it. The same applies to the Profile's Generation preferences row, and while generation is off every user sees both disabled with "Not available right now".
13. As a Free user, I want generation requests refused by the server with a clear "Premium required" error, so that the restriction doesn't depend on the app hiding a button.
14. As a Premium user, I want the same Quota as every other Premium user, so that the rules are simple.

### Signup

15. As the operator, I want a setting that makes signup need an Invite (the default), open to anyone, or closed entirely, so that I can start closed and open up later without code changes.
16. As a visitor, I want the app to show only the signup options the server allows (an Invite field, no register link when closed), so that I'm not offered something that will be refused.
17. As an admin, I want to create an Invite and choose the Plan it gives the new account (Free by default), so that people I trust can start as Premium.
18. As an admin, I want an Invite shown as an easy-to-read code with a button that copies a signup link containing it, so that I can send it in a chat.
19. As someone invited, I want the register screen to fill in the code from the link, so that I only need a username and password.
20. As an admin, I want Invites to expire after 48 hours by default, configurable, so that a leaked code stops working soon.
21. As someone invited, I want my code to stay valid if signup fails for another reason (username taken, weak password), so that I can fix it and try again.
22. As the operator, I want an Invite to be usable exactly once, even when two people try it at the same moment, so that one code can't create several accounts.
23. As an admin, I want to see pending Invites and revoke any of them, so that I can cancel a code I sent by mistake.
24. As the operator, I want used, expired and revoked Invites kept with who created them, when, the Plan they set and which account used them, so that I can always tell how an account got in.
25. As a user deleting my account, I want the Invite I used to no longer point to me, so that no trace of me remains.
26. As the operator, I want requests with a missing or wrong Invite refused before the password is hashed, so that bots without a code can't use my CPU.

### Login and rate limiting

27. As the operator, I want rate limiting always on, using Redis when configured and memory otherwise, so that signup and login are protected whatever the host.
28. As the operator, I want a warning logged when rate limits are kept in memory, so that I know they are per instance and weak on hosts that run several.
29. As the operator, I want to name the proxies whose client-IP headers the server trusts, and optionally which header to read, so that rate limits see real visitors behind my host's proxy.
30. As a user, I want failed logins to block only the IP that made them, for my username, so that a stranger can't lock me out of my own account.
31. As the operator, I want the number of failed logins allowed per IP and username in 15 minutes to be a setting (default 5), so that I can tighten it if logs show targeted guessing.

## Implementation Decisions

### Domain

- New glossary terms: **Quota** (now defined precisely), **Plan**, **Premium**, **Invite**. "Generation access" and `can_generate` are replaced by Premium and `plan`.

### Counting failed Generations

- A failed Generation counts against the Quota if the Provider sent a reply: no valid questions, output limit reached, refusal, or a timeout after the reply started.
- It doesn't count if no reply arrived: connection errors, 5xx and overloaded responses, a timeout before the reply started, or being interrupted by a restart.
- The quiz generator module reports which of the two happened, for example with an error type the Generation service checks. The Generation records it (for example a `counted` flag set when it fails), so Quota queries don't have to infer it from the error text.
- This replaces story 58 of the generation spec.

### Input cap and existing questions

- New setting `GENERATION_MAX_INPUT_BYTES` (default 150 KB): the size of everything sent as the user message (Study Notes, focus, reason, question being replaced, liked and existing questions).
- `GENERATION_MAX_NOTES_BYTES` stays and is still checked first for new quizzes, with its own message.
- ~~For "generate more" and regenerate, the message is built in priority order until the cap is reached: Study Notes, focus, the question being replaced and the reason, then thumbs-up questions, then the other existing questions newest first. Lower-priority questions that don't fit are left out.~~ Replaced by the input-cap priority in [Question Ratings](question-ratings.md#prompt).
- If the Study Notes and the question being replaced (with focus and reason) are over the cap on their own, the Generation is refused before calling the Provider, with a validation error. Since [Question Ratings](question-ratings.md#prompt) this check also counts the user's generation instructions, and its message names them.
- The user-supplied question being replaced is checked against the same limits as any question (alternatives, extra wrong answers, option wordings).

### Output limit and token counts

- The output token limit is about 2,500 per question asked for plus a fixed margin, at most 64,000. Constants live with each Provider's generator. The model setting is unchanged.
- The quiz generator's result carries input and output token counts from the Provider's reply. The Generation stores them (also for failed Generations that got a reply). They aren't returned to users or shown anywhere yet.

### Parallel requests

- Creating a Generation locks the user's row at the start of the transaction, before the pending and Quota checks, with a no-op write (`UPDATE users SET id = id WHERE id = ?`). On Postgres it takes the row lock; on SQLite it takes the write lock before anything is read, so a second request waits on the busy timeout. (A plain read-then-write transaction on SQLite fails the second request with `SQLITE_BUSY` instead.)

### Quiz size

- `MaxQuestionsPerQuiz` drops from 500 to 100. It applies on create, update and import, so saving a Draft from "generate more" that would go over is refused with the existing message.

### Plan

- User's `can_generate` is replaced by `plan` (`free` | `premium`, default `free`) everywhere: column, Go model, JSON, Dart model, docs.
- Admins are always effectively Premium. `/users/me`, the `user` in the `POST /sessions` response and `GET /users` report the effective Plan (the first two also name the Provider for Premium users while generation is on), and `PATCH /users/:id` accepts `{plan}` and sets the stored one.
- Generation endpoints refuse non-Premium users with a "Premium required" error code, replacing the current "no access" one.
- The Add Quiz screen and the Profile's Generation preferences row are never hidden: they show disabled with a "Premium feature" note for Free users, or "Not available right now" for Premium users while generation is off. The Admin → Users switch becomes a Plan control.
- Existing development databases aren't migrated: `can_generate` users start Free and are set to Premium by hand.

### Registration mode and Invites

- New setting `REGISTRATION_MODE`: `invite` (default), `open`, `closed`. A new public endpoint, for example `GET /registration`, returns the mode so the app can adapt the login and register screens.
- New stored resource **Invite**:
  - code
  - Plan it sets
  - who created it, and when
  - expiry time
  - when it was used, and which user used it
  - when it was revoked
  
  Its state follows from those fields: pending, used, expired or revoked.
- The code is 12 characters from an alphabet without look-alike characters (no `0/O`, `1/I/l`), shown as `XXXX-XXXX-XXXX`, generated with a cryptographic random source. Input is matched ignoring case and dashes.
- New setting `INVITE_EXPIRY` (default 48 hours).
- Admin-only endpoints: create (with Plan), list pending, revoke. They follow the existing route style, for example `POST /invites`, `GET /invites`, `POST /invites/:id/revocation`.
- `POST /users` accepts `invite_code`. In `invite` mode the code is checked before the password is hashed. A missing, wrong, used, expired or revoked code gets one generic "invalid invite" error, so codes can't be probed by their state. In `closed` mode signup is refused. In `open` mode any code is ignored and the account is Free.
- Using the code and creating the user happen in one transaction. The Invite is claimed with a conditional update (only if still unused, unrevoked and unexpired), and the transaction rolls back if user creation fails, so the code stays valid.
- Deleting an account clears the `used by` link on its Invite and keeps the rest.
- Admin → Users screen gains a pending-Invites section with create (Plan picker), copy code, copy link (`/register?invite=…`) and revoke. The register screen reads `invite` from the URL.

### Rate limiting and client IP

- `RATE_LIMIT_ENABLED` and `RATE_LIMIT_GRACEFUL_FALLBACK` are removed. Rate limiting is always on.
  - With `REDIS_URL` set it uses Redis, and the server refuses to start if Redis can't be reached.
  - Without it, it uses an in-memory store and logs a warning that limits are per instance.
- The existing rate settings (`RATE_LIMIT_LOGIN`, `RATE_LIMIT_REGISTER`, `RATE_LIMIT_API`) stay.
- New settings `TRUSTED_PROXIES` (comma-separated IPs or CIDR ranges, default none) and `CLIENT_IP_HEADER` (optional, for example `X-Real-IP`) feed Gin's trusted-proxy configuration. With the defaults, the IP is the direct connection's, as today.
- Before relying on these on a real host, deploy and log the incoming headers and connection address, and send a forged `X-Forwarded-For` to see whether the host replaces or appends to it.

### Login lockout

- User's `failed_attempts` and `locked_until` are removed, along with account lockout.
- Failed password checks are counted in the rate-limit store, keyed by client IP and normalized username, in a 15-minute window. When the count reaches `LOGIN_MAX_FAILURES` (default 5), that IP's further attempts for that username are refused until the window passes. A successful login clears the count.
- The same counter applies to the authenticated actions that ask for the password again (change password, clear history, delete account).

### Configuration

- New: `GENERATION_MAX_INPUT_BYTES`, `REGISTRATION_MODE`, `INVITE_EXPIRY`, `TRUSTED_PROXIES`, `CLIENT_IP_HEADER`, `LOGIN_MAX_FAILURES`.
- Removed: `RATE_LIMIT_ENABLED`, `RATE_LIMIT_GRACEFUL_FALLBACK`.
- The API README stays the single source for configuration.

### Delivery order

Each step is shippable on its own and committed with its tests:

1. Generation cost controls: counted failures, input cap with trimming, scaled output limit, token counts, user row lock, 100-question quizzes.
2. Plan / Premium.
3. Registration mode and Invites.
4. Rate limiting always on, client IP settings, lockout per IP and username.

## Testing Decisions

- As in the generation spec, test behaviour observable at the HTTP boundary (status codes, bodies, what later requests see), not internals.
- **Seam A (main seam): the API router over HTTP**, with a SQLite database per test and the fake quiz generator. Add:
  - counted vs. uncounted failures: the fake generator returns a "replied" failure (invalid output) and a "no reply" error, and the Quota reflects only the first
  - input cap: a quiz over the cap still generates, with the fake generator's received input showing liked and newest questions kept and oldest dropped; refusal when the notes and the replaced question alone are over
  - token counts stored from the fake generator's result
  - 100-question limit on create and update
  - Plan: Free refused with "Premium required", Premium allowed, admin always Premium, `PATCH /users/:id` with `plan`, effective Plan in `/users/me`
  - registration modes; Invites: create, list pending, revoke, use once, expiry, generic error for every bad state, code still valid after a failed signup, Plan applied, link cleared on account deletion
  - always-on rate limiting, with the server built on the in-memory store (Redis is the same limiter library behind the same interface)
  - login lockout per IP and username: another IP (set through the trusted-proxy header in tests) can still log in, success clears the count, limit configurable
  - concurrency: two Generation requests at once, and two signups with one Invite; on SQLite, checked by asserting the second is refused
- **Seam C: each Provider's generator against `httptest`.** Add: the output limit sent scales with the question count; token counts parsed from the reply; replied vs. no-reply errors classified correctly (4xx/5xx/connection errors vs. refusal, output limit, invalid JSON).
- **Seam B (Flutter models):** reading `plan` from the user JSON only. Building the Invite link and reading the code from the register URL stay in the screens, which have no widget tests, as in the generation spec.

## Out of Scope

- Payments and buying Premium; per-Plan Quotas; Plans beyond Free and Premium.
- Premium features other than generation.
- A screen showing token use or costs.
- A **Server Quota** capping all Generations together. With signup closed and Premium granted by hand, total cost is bounded by the number of Premium users times the Quota, and a Provider-side spending limit catches the rest. Bring it back before opening Premium to many users or charging for it.
- CAPTCHA and email verification. Invites are the gate while signup is closed; revisit before switching to `open`.
- Choosing the host and checking its proxy behaviour (see "Rate limiting and client IP").
- Migrating `can_generate` in existing databases.

## Further Notes

- The generation spec's story 58 is replaced by stories 1 and 2 here.
- `docs/api-endpoints.md` must be updated for: `plan`, `/invites`, `GET /registration`, `invite_code` on `POST /users`, the new error codes (Premium required, invalid invite, input too large).
- The API README should recommend setting a monthly spending limit on the Provider account that owns `GENERATION_API_KEY`: it is the only cap on admins' Generations and the backstop against counting bugs or a leaked key.
- Before setting `REGISTRATION_MODE=open`, add a human check (for example Cloudflare Turnstile) to signup. Rate limiting alone allows thousands of accounts a day from rotating IPs.
