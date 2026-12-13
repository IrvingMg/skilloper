# Spec: Server settings

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [ADR 0006](../adr/0006-server-settings-live-in-the-database.md), [ADR 0004](../adr/0004-admin-env-vars-only-create-the-first-admin.md), [ADR 0002](../adr/0002-generations-run-as-in-process-background-jobs.md), [Abuse and cost protection](abuse-and-cost-protection.md), [Quiz generation from Study Notes](quiz-generation-from-study-notes.md)

## Problem Statement

Everything about **Generation** and sign-up is set through env vars. To change the model, the **Quota**, the size of a **Generation**, the registration mode or how long **Invites** last, the **Operator** edits the deploy config and restarts the server. On the current host every env change is a redeploy, and a restart loses every running Generation, so users see failures for what should be a routine adjustment. The Operator and the **Admin** are usually the same person, but these choices change often and depend on cost and on who should be let in, while secrets, security limits and infrastructure rarely change.

In the app, the Profile screen is a single list that mixes personal entries with the Admin's, and the screens that hold settings (Profile, the Admin's users screen, Generation preferences) each have their own layout, their own section style and their own way of saving. The app also assumes fixed limits for questions and Study Notes size, which would be wrong as soon as those limits could change.

## Solution

Product and cost choices become **Server settings**: an Admin changes them in the app, and they apply from the next request without a restart. Their env vars are removed. The Operator keeps secrets, the **Provider**, security limits and infrastructure as env vars (ADR 0006).

| Server setting | Default | Allowed range | Replaces |
|---|---|---|---|
| Model | The Provider's default model | Any model the Provider accepts, checked on save | `GENERATION_MODEL` |
| Quota (questions per user per 24 hours) | 100 | 0 to 10,000; 0 means only Admins can generate | `GENERATION_DAILY_QUESTION_QUOTA` |
| Max questions per Generation | 30 | 1 to the most questions a **Quiz** can hold (100) | `GENERATION_MAX_QUESTIONS` |
| Max **Study Notes** size | 100 KB | 1 KB to 500 KB | `GENERATION_MAX_NOTES_BYTES` |
| Registration mode | Invite | Invite, open or closed | `REGISTRATION_MODE` |
| Invite expiry | 48 hours | 1 hour to 30 days | `INVITE_EXPIRY` |

- `GENERATION_ENABLED` is removed. Generation is available whenever the Provider's API key is set. There is no on/off switch: the Provider's spend limit, a Quota of 0, or removing the key cover pausing it.
- `GENERATION_MAX_INPUT_BYTES` is removed. The cap on the whole prompt becomes the Study Notes limit plus 50 KB.
- `GENERATION_PROVIDER` and `GENERATION_API_KEY` (and its file variant) stay with the Operator.

In the app, Profile is grouped into labelled sections, with an Admin section holding **Users & invites** and a new **Server settings** screen. Every settings screen shares one page layout, one section style and one way of saving.

## User Stories

### Admin: changing Server settings

1. As an Admin, I want to change the model in the app, so that I can move to a newer or cheaper model without editing deploy config.
2. As an Admin, I want to change the Quota in the app, so that I can adjust spending as I learn what Generation costs.
3. As an Admin, I want to change the most questions one Generation may ask for, so that I can control how large and expensive one Generation is.
4. As an Admin, I want to change the largest Study Notes a Generation accepts, so that I can control how much text each Generation sends to the Provider.
5. As an Admin, I want to change the registration mode between invite, open and closed, so that I can let people in or stop sign-ups when I choose.
6. As an Admin, I want to change how long new Invites last, so that I can match how quickly the people I invite usually sign up.
7. As an Admin, I want a change to apply from the next request, so that I can see its effect straight away.
8. As an Admin, I want a change never to restart the server, so that running Generations aren't lost.
9. As an Admin, I want running Generations to finish on the settings they started with, so that a change never breaks work in progress.
10. As an Admin, I want Invites created before a change to keep the expiry they were given, so that a code I already handed out doesn't expire early or late.
11. As an Admin, I want saving a model the Provider doesn't accept to be refused with the Provider's reason, so that a typo never makes every Generation fail.
12. As an Admin, I want the model field to start with the Provider's default, so that I only type a model when I want a different one.
13. As an Admin, I want to see which Provider the server uses next to the model, so that I know which models make sense.
14. As an Admin, I want each number field to show its allowed range, so that I know what I can enter before saving.
15. As an Admin, I want the server to refuse values outside each range with a message naming the field and the range, so that I can't save a setting that can never work.
16. As an Admin, I want a save with one invalid field to change nothing, so that I never end up with half my changes applied.
17. As an Admin, I want to change only some settings in one save, so that the others stay as they are.
18. As an Admin, I want to set the Quota to 0 to pause Generation for everyone but Admins, so that I can stop spending without opening the Provider's console.
19. As an Admin, I want a Save button that's enabled only when I've changed something, so that I know whether there's anything to save.
20. As an Admin, I want to be asked before leaving the screen with unsaved changes, so that I don't lose them by accident.
21. As an Admin, I want a clear confirmation when settings are saved, so that I know they're in force.
22. As an Admin, I want Server settings to load with a retry when they fail, so that a network blip doesn't leave me stuck.

### Admin: still a user

23. As an Admin, I want to keep every feature an ordinary user has, including creating, generating and playing Quizzes, so that I can manage the server and use it with one account.
24. As an Admin, I want no Quota of my own, so that I can test Generation right after changing settings.
25. As an Admin, I want to try a Generation myself after changing the model, so that I can judge the new model's Questions before my users do.

### Users

26. As a user, I want the Create quiz flow to use the current maximum number of questions, so that the app never offers more than the server allows or stops me below it.
27. As a user, I want the Create quiz flow to use the current Study Notes size limit, so that the size warning matches what the server accepts.
28. As a user, I want the Create quiz flow to read the current limits when I open it, so that a change made while I was signed in is already in force there.
29. As a user, I want a request that breaks a limit changed since I last loaded it to fail with a clear message, so that I know what to change.
30. As a user, I want the app's limits to be only a guide and the server to decide, so that the limits are the same for everyone.
31. As a **Premium** user, I want to keep being told which Provider receives my Study Notes, so that I know where my material goes.
32. As a user on a server whose Quota is 0, I want Generation to tell me I have no Quota left, so that I understand why I can't generate.
33. As someone signing up, I want sign-up to follow the registration mode in force right now, so that I can join as soon as an Admin opens sign-up.
34. As someone with an Invite, I want my code to keep the expiry it was created with, so that it works for as long as I was told.

### Operator

35. As the Operator, I want secrets, the Provider, the API key, rate limits, failed-login limits and token lifetimes to stay in my configuration, so that a stolen Admin account can't weaken security or move Study Notes to another company.
36. As the Operator, I want Generation available whenever the API key is set, so that there's one fewer variable to keep in step.
37. As the Operator, I want Generation unavailable when no API key is set, so that a server without a key never offers it.
38. As the Operator, I want every Server setting to start at a sensible default on a new server, so that I don't have to set anything before the first start.
39. As the Operator upgrading a server, I want the defaults to equal the old env defaults, so that an upgrade with untouched env vars behaves as before.
40. As the Operator upgrading a server, I want it to start even with the removed env vars still set, so that the upgrade doesn't take the service down.
41. As the Operator, I want one warning on start for each removed env var that's still set, naming where that setting lives now, so that I know why changing it does nothing.
42. As the Operator, I want those warnings never to include the values, so that nothing I put in config ends up in logs.
43. As the Operator, I want each Server settings change logged with the Admin who made it and the old and new value, so that I can see what changed and when.
44. As the Operator, I want the README and example env file to stop listing the removed vars and to point to Server settings, so that the docs match the server.

### Profile and settings screens

45. As a user, I want Profile grouped into a **Generation** section (Generation preferences) and an **Account** section (Change password, Reset quiz history, Delete account), so that I find things quickly.
46. As a user, I want Log out to stay below the sections, so that it's where I expect it.
47. As an Admin, I want an **Admin** section at the end of Profile with Users & invites and Server settings, so that managing the server is in one place.
48. As a user who isn't an Admin, I want to see no Admin section, so that Profile shows only what I can use.
49. As an Admin, I want Delete account to stay hidden, as today, so that a server can't lose its last Admin through the app.
50. As an Admin, I want the users screen named Users & invites, with a subtitle saying it manages Plans and invites, so that its name says what it holds.
51. As an Admin, I want Invites to stay on the same screen as users, so that I can create an Invite while looking at who's already in.
52. As a user, I want Generation preferences split into an "Instructions" section and a "Learn from ratings" section, so that the screen reads like the others.
53. As a user, I want Generation preferences to ask before I leave with unsaved changes, so that I don't lose instructions I've typed.
54. As an Admin, I want Server settings split into a "Generation" section and a "Sign-up" section, so that related choices sit together.
55. As a user, I want every settings screen to look and behave the same way (layout, sections, loading, errors, saving), so that the app feels like one product.

## Implementation Decisions

### Storing and serving Server settings

- Server settings are stored as a single row, created with the defaults on the first start without one. Auto-migration creates its table.
- A settings module owns loading, defaults, ranges and saving. The server loads the settings at start and keeps them in memory, replacing them after each successful save. This is correct for one instance only (ADR 0006).
- Two Admin-only endpoints on the settings resource: read returns every setting; a partial update takes any subset, checks every range before writing, saves all or nothing, and returns the full settings. Non-Admins get the existing "Admin required" error. Out-of-range values return a validation error naming the field and its range.
- The read response also includes the Provider's name as read-only information.
- When an update changes the model, the server first sends the smallest possible request to the Provider with that model, using the configured key. A refusal returns a validation error carrying the Provider's message, and nothing is saved.
- Each successful update logs one info line per changed field with the Admin's username, the field, the old value and the new value.

### Using the settings

- The generator interface gains a check method for a model, and takes the model for each Generation instead of fixing it when it's built. The next Generation uses the current model; running ones keep theirs.
- The Generation service reads the Quota, max questions and Study Notes limit from the current settings on every request. The prompt cap is the Study Notes limit plus 50 KB.
- Registration reads the mode from the current settings on every request, and so does the public endpoint that reports it.
- Creating an Invite uses the current expiry; existing Invites are unchanged.
- Admins stay exempt from the Quota.
- Generation is available exactly when the API key is set. The Generation "enabled" flag and its validation are removed; the Provider is validated whenever a key is set.

### What the app is told

- The user payload returned by login, refresh and the current-user endpoint carries the Provider's name (as today: only for Premium users, and empty when no key is set), the max questions per Generation and the max Study Notes size. These only drive what the app shows; the server enforces every limit itself.
- The app drops its built-in values for those two limits and reads them from the current user. The Create quiz flow reloads the current user when it opens.

### Config

- Config stops reading `GENERATION_ENABLED`, `GENERATION_MODEL`, `GENERATION_DAILY_QUESTION_QUOTA`, `GENERATION_MAX_QUESTIONS`, `GENERATION_MAX_NOTES_BYTES`, `GENERATION_MAX_INPUT_BYTES`, `REGISTRATION_MODE` and `INVITE_EXPIRY`.
- At start, for each of those that is set, it logs one warning naming the var and where the setting lives now, never its value. This is a fixed list checked for presence only; the values are never read or used.
- The API README and the example env file drop the removed vars and point to Server settings, in the same change as the code.

### App screens

- A shared **settings section** widget: an optional title, an optional action next to it, and a bordered card with dividers between its children. It replaces the private section widgets of the users screen and the hand-built card on Profile.
- A shared **settings page** widget: the app bar title, the loading and error states with retry, and the centred column with a 720px maximum width. Editable pages give it a "changed" flag and a save action; it shows the Save button, enabled only when something changed, and asks "Discard changes?" when the user leaves with unsaved changes.
- Profile uses the section widget for Generation, Account and, for Admins only, Admin.
- The Admin's users screen is renamed Users & invites and moves to the shared page and section widgets; its content is unchanged.
- Generation preferences moves to the shared page with sections "Instructions" and "Learn from ratings", keeping its explicit Save and its "Clear learned feedback" action.
- A new Server settings screen on the shared page: a "Generation" section (Provider shown read-only, model, Quota, max questions, max Study Notes size, each number field showing its range) and a "Sign-up" section (registration mode, invite expiry).

## Testing Decisions

- Good tests check behaviour a user or client can see: HTTP responses, what a later request does, what the screen shows. They don't check internal structures, how settings are cached or which function was called.
- **API, through the real server over HTTP** (main seam). The existing test setup starts the whole server on a fresh SQLite database, with a fake standing in for the Provider. Prior art: the generation, registration, users and bootstrap tests. Cover:
  - a new server returns the defaults
  - each range's edges are accepted, and values just outside are refused with the field named
  - a partial update leaves other fields unchanged, and an update with one invalid field changes nothing
  - non-Admins get 403 on read and update
  - a model the fake refuses is not saved and the error carries its message; an accepted model is used by the next Generation
  - after a change, the next Generation follows the new Quota, max questions and Study Notes limit
  - a Quota of 0 refuses non-Admins and not Admins
  - registration follows the current mode, and the public mode endpoint reports it
  - a new Invite uses the current expiry, and an existing one keeps its own
  - the user payload carries the current limits, and the Provider's name only for Premium users
- **Config loading** (existing seam, prior art: the existing config tests). Cover: Generation is available exactly when a key is set, and each removed var that's set produces one warning that names it and leaves out its value.
- **App widget tests** (existing seam, prior art: the existing widget and screen tests). Cover:
  - the shared settings page enables Save only when something changed and asks before leaving with unsaved changes
  - Profile shows the Admin section only to Admins
- No service-level unit tests are added; the HTTP seam already covers that behaviour.

## Out of Scope

- An on/off switch for Generation.
- Per-user or per-Plan Quotas.
- Changing the Provider, the API key, rate limits, failed-login limits or token lifetimes in the app.
- A history of changes in the app; the log is the record.
- Keeping settings consistent across several server instances.
- Changing the content of the Users & invites screen beyond its name and layout.

## Further Notes

- Before deploying, set a spend limit in the Provider's console; it is the real cap on cost (ADR 0006).
- After the first deploy, check in the app that the model and Quota match what was set in the host's env, then remove the eight removed vars from it.
