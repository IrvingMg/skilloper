# Spec: Quiz generation from Study Notes

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [ADR 0001](../adr/0001-all-quiz-creation-goes-through-the-draft-wizard.md), [ADR 0002](../adr/0002-generations-run-as-in-process-background-jobs.md), [ADR 0003](../adr/0003-study-notes-are-not-stored.md)

## Problem Statement

To turn their **Study Notes** into a **Quiz** today, a user copies a long prompt from the help screen into ChatGPT or Claude, pastes in their notes, and copies the JSON back into the import screen. If the JSON is wrong, they go round the loop again. The imported quiz is saved straight away, without the user ever seeing the questions, so mistakes only turn up later, while they're answering. When a question turns out to be wrong or weak, there is no way to fix it from its source, and no way to get more questions from the same material without doing the whole manual loop again.

Creating a quiz is also split in two: the wizard (build by hand) and import (save directly) behave differently and share nothing.

## Solution

Users who have been given access can generate a quiz from their **Study Notes** inside Skilloper. They paste text or upload a `.md`/`.txt` file, choose how many questions they want and an optional focus, and the server asks the **Provider**'s LLM (OpenAI or Anthropic, chosen by the operator) to write the questions in the background. The result arrives as a **Draft** in the same wizard used to build quizzes by hand. The user reviews and edits it there, and the quiz exists only once they save.

All quiz creation is unified: building, importing and generating all produce a **Draft** in one wizard (Details → [Study Notes] → Questions → Review), and saving always goes through the same endpoint. Import no longer saves directly.

~~**Study Notes** are stored with the quiz, so later the user can **generate more** questions or **regenerate** a single question from the quiz's edit view.~~ Replaced by [Study Notes are not stored](study-notes-are-not-stored.md): notes are never stored, and the user gives them again (once per editing session) to generate more or regenerate, on any Draft. While answering, users give questions a **Rating** (thumbs up or down, with an optional reason on a thumbs down). A thumbs down marks a question to fix and feeds the regeneration reason. A thumbs up marks a question as a good example for future generations.

Admins decide who can generate (by setting each user's Plan, see [Abuse and cost protection](abuse-and-cost-protection.md)) and can see all users on an Admin → Users screen. A daily quota and a global switch keep costs under control.

## User Stories

### Unified creation wizard

1. As a user, I want building, importing and generating a quiz to all start from the same "Add quiz" screen, so that I have one obvious place to create quizzes.
2. As a user, I want every creation path to end in the same Details → Questions → Review wizard, so that I learn one way of reviewing and saving.
3. As a user importing JSON, I want to see the imported questions in the wizard before anything is saved, so that I can catch mistakes before they reach my quiz list.
4. As a user importing JSON, I want validation errors in my JSON reported with the same messages as today, so that I can fix the file.
5. As a user importing JSON, I want the quiz's title, description, type and max options from the file to fill in the Details step, so that I don't type them again.
6. As a user, I want to edit, delete and reorder imported or generated questions in the wizard exactly as I would hand-built ones, so that every Draft is fully under my control.
7. As a user, I want to pick an optional collection in the Details step, so that a new quiz lands where it belongs without moving it afterwards. See [New Quiz details and collection picker](new-quiz-details-and-collection-picker.md) for the picker and Import opening on Details.
8. As a user, I want leaving the wizard with unsaved changes to ask me for confirmation, so that I don't lose a Draft by accident.
9. As a user, I want saving the wizard to be the only thing that creates the quiz, so that nothing appears in my list until I accept it.
10. As a user who prefers the manual approach, I want the copy-paste prompt on the import help screen to keep working, so that I can still use any LLM chat, even without Premium.

### Generating a new quiz

11. As a Premium user, I want a "Generate" option on the "Add quiz" screen, so that I can create a quiz from my Study Notes.
12. As a user who can't generate, I want the Generate option shown disabled with the reason, so that I know it exists and why I can't use it (it was hidden at first; see [Abuse and cost protection](abuse-and-cost-protection.md)).
13. As a user generating a quiz, I want to fill in Details (title, description, type, max options, collection) first, as in the other paths, so that the flow is familiar.
14. As a user, I want a Study Notes step where I can paste text, so that I can generate from notes I have open elsewhere.
15. As a user, I want to upload a `.md` or `.txt` file as my Study Notes, so that I don't have to copy large files by hand.
16. As a user, I want a live size indicator showing KB used, the limit and an approximate page count, so that I understand how much material I can use.
17. As a user, I want to be stopped before submitting if my Study Notes are over the size limit, so that I don't wait only to fail.
18. As a user, I want to choose how many questions to generate, up to a maximum, so that the quiz is the size I want.
19. As a user, I want to give an optional focus (for example "only chapter 3"), so that the questions cover what I care about.
20. As a user, I want the max options I set in Details to limit the generated questions, so that the questions fit the quiz settings.
21. As a user, I want to be told which **Provider** my Study Notes are sent to for generating the questions, so that I can decide whether to share the material.
22. As a user, I want to see a waiting state while the Generation runs, so that I know it's working and roughly what's happening.
23. As a user, I want the generated questions to appear in the Questions step when the Generation finishes, so that I can review them right away.
24. As a user, I want the questions to use only facts from my Study Notes, in the same language as the notes, so that I practise what I'm studying.
25. As a user, I want each generated question to include an explanation, rephrasings, option wordings and extra wrong answers as in the manual prompt, so that generated quizzes are as rich as well-made imports.
26. As a user, I want to be told how many generated questions were dropped for being invalid, so that I know why I got fewer than I asked for.
27. As a user, I want a clear message when a Generation fails (provider error, no valid questions, interrupted by a restart), so that I know to retry.
28. As a user whose Study Notes contained images or embedded base64 images, I want them removed with a notice that only text is used, so that I understand why diagrams aren't reflected.
29. ~~As a user, I want my Study Notes to be stored with the quiz when I save a generated Draft, so that I can generate more or regenerate later without uploading them again.~~ Replaced by [Study Notes are not stored](study-notes-are-not-stored.md).
30. As a user who closed the wizard before saving a generated Draft, I want the Generate screen to offer "Resume" or "Discard" for my most recent unsaved Generation, so that I don't lose questions I've already used quota on.
31. As a user, I want to be told I can't start a second Generation while one is still pending, so that I understand why my request was refused.

### Generate more and regenerate

32. ~~As a user editing a quiz that has Study Notes~~ As a user editing any Draft ([Study Notes are not stored](study-notes-are-not-stored.md)), I want a "Generate more" action in the Questions step, so that I can add new questions from the same material.
33. As a user generating more, I want to choose the count and an optional focus, so that I can expand a specific area.
34. As a user generating more, I want new questions that don't repeat ones already in the quiz, so that the quiz grows instead of duplicating itself.
35. As a user generating more, I want my thumbs-up questions used as examples of the style I like, so that new questions match the ones I rated well.
36. As a user, I want newly generated questions marked "new" in the list until I save, so that I can tell them apart and review them.
37. As a user, I want a "Regenerate" action on each question card ~~of a quiz that has Study Notes~~ of any Draft ([Study Notes are not stored](study-notes-are-not-stored.md)), so that I can replace one weak question.
38. As a user regenerating a question, I want to give an optional reason, so that the replacement fixes what was wrong.
39. As a user regenerating a thumbs-down question, I want the reason pre-filled from my Rating, so that I don't have to explain twice.
40. As a user, I want a warning before regenerating a thumbs-up question, so that I don't replace a good question by accident.
41. As a user, I want a regenerated question marked "replaced" until I save, so that I can compare and undo by discarding changes.
42. As a user, I want nothing generated to be saved until I press "Save Changes", so that follow-up Generations go through the same review as new quizzes.
43. ~~As a user editing a quiz built by hand or imported, I don't want to see Generate more or Regenerate, so that I'm not offered actions that need Study Notes.~~ Replaced by [Study Notes are not stored](study-notes-are-not-stored.md): every Draft offers them.

### Ratings

44. As a user in practice mode, I want to give a question a thumbs up or thumbs down after its feedback and explanation are shown, so that I can rate it once I know the correct answer.
45. As a user in exam mode, I want to rate questions on the results screen, where the correct answers are revealed, so that my Rating isn't a guess.
46. ~~As a user giving a thumbs down, I want optional quick reasons (wrong answer, unclear, too easy, off-topic) and free text, so that I can say what's wrong quickly.~~ Replaced by story 4 of [Question Ratings](question-ratings.md): eight quick reasons, several at once, plus a note.
47. As a user, I want to change or remove a Rating later, so that it reflects what I currently think.
48. As a user, I want to rate any question, including hand-built and imported ones, so that I can mark anything that needs fixing.
49. ~~As a user editing a quiz, I want to see each question's Rating in the Questions step, so that I know which ones to fix.~~ Replaced by stories 3 and 9 of [Question Ratings](question-ratings.md): rate in the Questions step and filter by "Needs fixing".
50. As a user, I want a question's Rating kept when I save the quiz, so that editing other questions doesn't wipe my Ratings.
51. As a user, I want a question's Rating cleared when I edit or regenerate that question, so that old feedback doesn't stick to new content.
52. As a user, I want my past attempt results unchanged when questions are regenerated, so that my history stays accurate.

### Access, quota and admin

53. As an admin, I want an Admin → Users screen listing all users and each one's Plan, so that I can manage access without curl.
54. As an admin, I want to set each user's Plan (Free or Premium), so that I control who uses the paid feature.
55. As an admin, I want unlimited generation without needing the per-user switch, so that I can always test and use the feature.
56. As a non-admin, I want the Admin → Users screen hidden and its endpoints refused, so that access management stays with admins.
57. As a user with access, I want a daily quota on questions generated, and to see how many I have left before I generate (and when more become available once it runs out), so that I can plan around the limit.
58. ~~As a user, I don't want failed Generations counted against my quota.~~ Replaced by stories 1 and 2 of [Abuse and cost protection](abuse-and-cost-protection.md): a failed Generation counts if the Provider replied.
   Generations count when they start, whether or not they are saved. Discarding one doesn't give its questions back, because the provider was already paid.
59. As the operator, I want a single setting that turns generation off entirely, so that I can stop costs immediately.
60. As the operator, I want the provider key, model, quota and size limits set by environment variables, so that I can tune them without code changes.
61. As the operator, I want Generation records deleted automatically after 7 days, so that old records don't pile up. (They no longer hold Study Notes: [Study Notes are not stored](study-notes-are-not-stored.md).)
62. As the operator, I want Generations interrupted by a restart marked failed at startup, so that none stay pending forever.

## Implementation Decisions

### Domain

- Use the glossary terms throughout code and UI: **Quiz**, **Question**, **Draft**, **Rating**, **Study Notes**, **Generation**.
- The Flutter wizard model already called `DraftQuiz` / `DraftQuestion` *is* the **Draft**. There is no separate review screen: the wizard is the review, and saving is accepting.

### Unified creation (ADR 0001)

- `POST /quizzes?dry_run=true` accepts the same inputs as `POST /quizzes` (a multipart file in either import format, or a JSON body), runs the same conversion and validation, and returns `200` with the quiz in the same shape as `GET /quizzes/:id?view=edit`, without an `id`. Nothing is saved.
- The import screen calls the dry run and opens the wizard with the result as a pre-filled Draft in create mode, never edit mode. Import no longer saves directly. It opens on Details: see [New Quiz details and collection picker](new-quiz-details-and-collection-picker.md).
- The import endpoint's `title` / `description` / `type` / `max_options` query parameters, which are checked but never applied, are removed.
- The wizard gets a way to start from a pre-filled Draft (without an `id`) and an optional starting step.
- Details gains an optional collection picker for all paths. Create accepts a collection ID.
- The Add Quiz screen offers Build, Import and Generate, which is disabled with the reason when the user can't generate.

### Quiz generator module (provider boundary)

- A deep module with a small interface: given generation input (settings, Study Notes, optional focus, existing questions to avoid, liked questions as examples, and for regenerate the current question plus a reason), it returns questions in the simple import format, or an error. This is the only part that talks to an outside service.
- Two implementations, OpenAI and Anthropic, both using structured output with the same JSON schema for the simple import format. See **Providers** below.
- The prompt is a server-side file embedded in the binary, adapted from the copy-paste prompt (no settings block; settings filled in from the request). The copy-paste prompt on the help screen stays separate.
- The generator returns the questions and the model that actually answered.

### Providers

- One **Provider** per deployment, chosen by `GENERATION_PROVIDER` (`anthropic` by default, or `openai`). Every Generation on the server uses it.
- Configuration is shared by all providers: `GENERATION_API_KEY` and an optional `GENERATION_MODEL`. When the model is unset it defaults by provider: `gpt-4.1-mini` for OpenAI, `claude-opus-5-5` for Anthropic. The chosen model must support structured output.
- The prompt, the user message and the schema live in the shared generator code, so both providers send the same content and only the transport differs.
- OpenAI is called over plain HTTP (Chat Completions with `response_format: json_schema`).
- Anthropic is called through the official Go SDK (`anthropic-sdk-go`), streaming the request and reading the final message, with `output_config.format` for the schema and effort fixed at `medium`. The SDK takes no credential or base URL from the environment; only `GENERATION_API_KEY` is used.
- Anthropic requests turn on the server-side refusal fallback (`fallbacks: "default"`). A reply that still ends in a refusal fails the Generation with the generic provider error, as an OpenAI refusal does.
- Each Generation stores its provider and the model that answered (with a fallback, that is the fallback model). Generations created before this change are given provider `openai` and an empty model.
- `GET /users/me` and the `user` in the `POST /sessions` response return `generation_provider` (the Provider's display name, for example `Anthropic`) when the user is Premium and generation is enabled. The Study Notes step names it in its privacy notice.

### Generation (ADR 0002)

- New stored resource **Generation**: owner, kind (`new`, `more`, `regenerate`), ~~optional quiz ID, Study Notes snapshot (for `new`)~~ (both removed by [Study Notes are not stored](study-notes-are-not-stored.md)), requested question count, focus, reason, status (`pending`, `completed`, `failed`), error message, resulting Draft (same shape as the dry-run response), count of dropped questions, whether images were stripped, timestamps.
- `POST /generations` → `202 {id, status: "pending"}`. Three body forms (the `more` and `regenerate` forms are replaced by [Study Notes are not stored](study-notes-are-not-stored.md): they carry `study_notes` and the Draft's questions instead of `quiz_id`):
  - new: `{study_notes, question_count, focus?, max_options}`
  - more: `{quiz_id, question_count, focus?}`
  - regenerate: `{quiz_id, question: {…current content…}, reason?}`. It sends content rather than an ID, because question IDs change on every save.
- `GET /generations/:id` → `{status, error?, draft?, dropped_count, images_stripped}`. Owner only.
- A way for the app to find the user's most recent completed, unsaved `new` Generation, for Resume (for example a filtered `GET /generations`), and to discard it.
- The work runs in a goroutine in the API process. The app polls.
- LLM output passes through the same converter and validation as import. Invalid questions are dropped and counted. If none remain, the Generation fails.
- Before measuring and sending, the server strips Markdown image syntax and base64 data URIs from Study Notes and records that it did.
- Rules checked when a Generation is created:
  - generation is enabled globally
  - the user is Premium (admins always are)
  - the user has no other pending Generation
  - Study Notes are within the byte limit (default 100 KB)
  - question count ≤ 30
  - the daily quota is not exceeded: the sum of requested questions over the user's counted Generations in the last 24 hours (default 100; admins unlimited) — see [Abuse and cost protection](abuse-and-cost-protection.md) for which failed Generations count
  - ~~for `more` / `regenerate`, the user owns the quiz and the quiz has Study Notes~~ (removed by [Study Notes are not stored](study-notes-are-not-stored.md))
- At startup, pending Generations become failed ("interrupted, try again"). Generations older than 7 days are deleted (on startup and/or when new Generations are created).
- Failures and refusals use the existing `AppError` codes pattern (for example generation disabled, Premium required, already pending, quota exceeded, notes too large, no Study Notes).

### Quiz changes

- ~~Quiz gains a **Study Notes** text column (nullable). Quizzes built by hand or imported have none.~~ Removed by [Study Notes are not stored](study-notes-are-not-stored.md).
- `POST /quizzes` accepts an optional `generation_id`. The server checks that the Generation is the caller's, is `new` and is completed, ~~copies its Study Notes onto the new quiz,~~ and marks the Generation as saved so Resume no longer offers it.
- ~~The edit view (`GET /quizzes/:id?view=edit`) reports whether the quiz has Study Notes. The notes themselves don't need to be returned for the first version.~~ Removed by [Study Notes are not stored](study-notes-are-not-stored.md).

### Ratings

- ~~Question gains `rating` (`up` | `down` | null) and `rating_reason` (nullable text, used only with `down`).~~ Replaced by [Question Ratings](question-ratings.md): `rating_reasons` (codes) and `rating_note`.
- Setting and clearing during play: `PUT /quizzes/:id/questions/:qid/rating` with ~~`{rating, reason?}`~~ `{rating, reasons?, note?}` ([Question Ratings](question-ratings.md)), and `DELETE` on the same path. Owner only. This works during an attempt because question IDs are stable then.
- `PUT /quizzes/:id` accepts `rating` / `rating_reason` per question, so Ratings survive the delete-and-recreate save. The wizard clears them for questions that were edited or regenerated.
- The edit view and the attempt or results views return the Rating so the UI can show it.

### Users and admin

- ~~User gains `can_generate` (boolean, default false).~~ Replaced by `plan` (`free` | `premium`, default `free`; admins always Premium) in [Abuse and cost protection](abuse-and-cost-protection.md).
- `GET /users/me` returns ~~`can_generate` (true for admins)~~ the effective `plan`.
- `GET /users` (admin only) lists users with ID, username, admin flag and ~~`can_generate`~~ `plan`.
- `PATCH /users/:id` (admin only) accepts ~~`{can_generate}`~~ `{plan}`.
- The Flutter app gets an admin-only Admin → Users screen: a list with ~~a switch~~ a Plan control per user.

### Configuration

- New environment variables:
  - `GENERATION_ENABLED`
  - `GENERATION_PROVIDER` (`openai` or `anthropic`), `GENERATION_API_KEY`, `GENERATION_MODEL`
  - `GENERATION_DAILY_QUESTION_QUOTA` (default 100)
  - `GENERATION_MAX_NOTES_BYTES` (default 100 KB)
  - `GENERATION_MAX_QUESTIONS` (default 30)
- If generation is enabled without a key, or with an unknown provider, the server refuses to start. It also refuses to start while the old `OPENAI_API_KEY` or `OPENAI_MODEL` is set, naming the variable that replaced it.

### Suggested delivery order

Each step is shippable on its own:

1. Unified wizard: dry run, import into the wizard, collection picker.
2. Ratings.
3. Access: ~~`can_generate`~~ the Plan and the admin Users screen.
4. Generation: new quiz first, then generate more and regenerate, then Resume.

## Testing Decisions

- Good tests check behaviour you can observe at the module's boundary (HTTP status codes, response bodies, what's stored as seen through later requests), not internal functions or GORM calls. A refactor that keeps behaviour the same must not break tests.
- **Seam A (main seam, new): the API router over HTTP.** Build the real server with a SQLite database per test (SQLite is already the default driver, so this is just a fresh test database, in-memory or a temporary file) and inject a **fake quiz generator** in place of the Provider. Cover:
  - dry run (both import formats, validation errors, nothing saved)
  - create with `generation_id` (notes copied, ownership and status checks)
  - the Generation lifecycle: pending → completed or failed, dropped questions, failure when nothing is valid, image stripping
  - every refusal rule: disabled, not Premium, already pending, quota (including failed ones not counting), size limits, missing Study Notes, not the owner
  - restart recovery and cleanup after 7 days
  - Rating set and clear, Ratings carried through `PUT`
  - admin `/users` endpoints and refusal for non-admins
  - the effective `plan` and `generation_provider` in `/users/me`

  The fake generator must be able to return valid, partly invalid and empty output, return errors, and block until released, so tests can observe the pending state.
- **Seam B (existing): Flutter `DraftQuiz` / `DraftQuestion` model tests.** Cover loading a Draft from a dry-run or Generation response in create mode (no `id`), 0-based to 1-based answers, merging questions from "generate more" (marked new), replacing a question (marked replaced, Rating cleared), keeping Ratings through `toJson`, and clearing them on edit. Prior art: the existing Draft quiz model tests in the app's test folder.
- **Seam C (new, thin): each provider's generator against a fake HTTP server (`httptest`).** Check that the request carries the model, the schema, the settings, the existing and liked questions, and the reason (for Anthropic also the effort and the fallback setting); that structured replies are parsed into the simple format along with the answering model; and that HTTP errors and refusals come back as errors. No calls to real providers in tests.
- No widget tests for the wizard screens (there are none today, and seam B covers their logic).
- Prior art on the Go side: service tests next to the services they test (auth, format converter, parser registry) and the static server test, which already uses `httptest`.

## Out of Scope

- PDF, DOCX, URL and image input. Images are stripped from Study Notes, not used.
- ~~Adding to or replacing a quiz's Study Notes after it's created, and showing them in the edit view.~~ No longer applies: notes aren't stored, and each follow-up can use different notes ([Study Notes are not stored](study-notes-are-not-stored.md)).
- Choosing the Provider per user or per Generation, or falling back to the other Provider when one fails.
- A durable job queue. Generations running during a restart are lost (ADR 0002).
- Streaming questions as they're generated.
- Fixing the existing issue that editing a quiz breaks any attempt on it that is still in progress (question IDs change on save). Generate more and regenerate inherit this but don't make it worse.
- Quality dashboards or analytics based on Ratings.
- Admin management beyond the Plan (roles, user deletion, and so on).
- Sharing quizzes between users. Ratings are a single value per question because quizzes are private.

## Further Notes

- The copy-paste prompt in the docs and its copy on the import help screen stay as the manual fallback and are not changed by this work.
- `docs/api-endpoints.md` and `docs/quiz-schema.md` must be updated for: dry run, `/generations`, Ratings, `/users` admin endpoints, the new create fields (`generation_id`, collection), and the removed import query parameters.
- Question limits declared in code but not enforced (max questions per quiz, max alternative questions, max extra wrong answers) matter more once an LLM writes the content. The shared validation should enforce them, since generated output goes through it.
- Out-of-range answer indices are currently dropped silently during validation. For generated content it may be better to treat them as invalid questions (and count them as dropped). Decide this when implementing the shared validation.
