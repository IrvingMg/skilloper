# Spec: Study Notes are not stored

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [Quiz generation from Study Notes](quiz-generation-from-study-notes.md), [ADR 0003](../adr/0003-study-notes-are-not-stored.md)

## Problem Statement

When a user saves a generated **Draft**, their **Study Notes** are copied onto the **Quiz** and kept in plain text until the quiz is deleted. Each new-quiz **Generation** keeps another copy for 7 days. The user can't see or remove either copy without deleting the quiz. Notes may be confidential material from the user's work, and the operator ends up holding it with no reason to.

Keeping the notes doesn't save tokens: generate more and regenerate send the whole notes to the **Provider** every time. It also limits users. Quizzes built by hand or imported can never generate more, the notes of a quiz can't be updated, and an unsaved generated Draft can't generate more or regenerate until it is saved.

## Solution

Skilloper stores no Study Notes. Every Generation carries them in the request, and the server holds them only in memory while the Provider call runs.

The app keeps the notes in memory for the editing session. A user who just generated a quiz can generate more or regenerate right away, before saving, without giving the notes again. A user editing a saved quiz, or any Draft without notes in memory, gives them once at the first follow-up, and they are reused until the user leaves the wizard.

Generate more and regenerate send the Draft's current questions from the app, instead of the server loading the saved quiz. So they work on any Draft, saved or not, generated, built by hand or imported, and they see edits that aren't saved yet.

## User Stories

1. As a user, I want the Study Notes step to tell me my notes are sent to the Provider and not stored by Skilloper, so that I know where my material goes.
2. As a user who just generated a quiz, I want Generate more and Regenerate on the unsaved Draft, reusing the notes I already gave, so that I can shape the quiz before saving it.
3. As a user editing a saved quiz, I want to be asked for my Study Notes (paste or upload) the first time I generate more or regenerate, so that the Generation has material to work from.
4. As a user, I want the notes I gave kept for the rest of the editing session, so that I don't give them again for every question I regenerate.
5. As a user, I want to give different or updated notes when asked, so that new questions follow my current material.
6. As a user editing a quiz built by hand or imported, I want Generate more and Regenerate too, so that I can grow any quiz from my notes.
7. As a user, I want generate more to avoid repeating the questions currently in the wizard, including edits I haven't saved, so that duplicates aren't created from stale content.
8. As a user, I want my thumbs-up questions in the wizard used as examples, as before.
9. As a user who resumed a generated Draft after a reload, I want to be asked for the notes again at the first follow-up, since they weren't kept.
10. As a user, I want my notes gone when I leave the wizard, so that nothing lingers on my device either.

## Implementation Decisions

### API

- `POST /generations` takes an explicit `kind` (`new`, `more`, `regenerate`) and `study_notes` for every kind. `quiz_id` is removed.
  - new: `{kind: "new", study_notes, question_count, focus?, max_options, title?, description?, type?}`
  - more: `{kind: "more", study_notes, max_options, questions, question_count, focus?}`
  - regenerate: `{kind: "regenerate", study_notes, max_options, questions, question, reason?}`
- `questions` are the Draft's current questions in the internal format, each with its `rating` as `PUT /quizzes/:id` takes it. Questions rated `up` are sent to the Provider as liked examples, the rest as questions to avoid. It may be empty.
- `questions` holds at most the per-quiz question limit, and each question is checked against the [question limits](../quiz-schema.md#limits) with the same errors as the `question` to regenerate. The input cap still leaves out existing questions to fit, liked ones last.
- Image stripping, `STUDY_NOTES_REQUIRED` and `STUDY_NOTES_TOO_LARGE` apply to every kind.
- `NOT_QUIZ_OWNER` and `QUIZ_HAS_NO_STUDY_NOTES` no longer apply to Generations. `QUIZ_HAS_NO_STUDY_NOTES` is removed.

### Data

- **Generation** loses its Study Notes snapshot and its quiz ID. Discarding a Generation clears only its Draft. The 7-day cleanup stays, for Drafts and Quota records.
- **Quiz** loses its Study Notes column. The edit view no longer returns `has_study_notes`.
- `POST /quizzes` with `generation_id` still checks the Generation and marks it saved so Resume no longer offers it. It copies nothing.
- No migration: there is no production data. Existing development databases keep the old columns unused until they are reset.

### App

- The wizard owns the notes for its lifetime, in memory only, never in browser storage. The Study Notes step fills them when generating a new quiz.
- Generate more (Questions step) and Regenerate (each question card) show on every Draft when the user may generate. When no notes are in memory, the action first asks for them in a dialog with the same paste, upload, size indicator and privacy notice as the Study Notes step.
- Once notes are in memory, a "Change notes" action on the Questions step opens the same dialog filled with them, to edit or replace them.
- Resume restores the Draft without notes.
- Privacy notice: "Your notes are sent to {Provider} to write the questions. Skilloper doesn't store them."

## Testing Decisions

- **Seam A (API router over HTTP, fake generator):**
  - more and regenerate from a request with no saved quiz: the fake generator receives the given notes, the questions to avoid and the liked questions
  - `STUDY_NOTES_REQUIRED` / `STUDY_NOTES_TOO_LARGE` and image stripping for more and regenerate
  - question limits on `questions`, and the input cap leaving out existing questions
  - creating a quiz with `generation_id` marks it saved
  - nothing keeps the notes: after a Generation completes, and after saving a quiz from it, no table holds them. This is checked on the test database, the only place it can be seen.
- **Seam B (Flutter Draft model):** building the follow-up request from the Draft, with ratings and unsaved edits.
- Seam C (providers) is unchanged: the generator input keeps the same shape.

## Out of Scope

- PDF and Word input. When it comes, files follow this decision (ADR 0003): sent again with each follow-up, with prompt caching, a file size and page limit and an input-size Quota in that spec.
- Prompt caching for repeated follow-ups on the same notes.
- Keeping notes across reloads or devices.

## Further Notes

- Update `docs/api-endpoints.md` (generation body forms, create quiz `generation_id`, edit view, error table, discard) when this ships.
- Superseded parts of [Quiz generation from Study Notes](quiz-generation-from-study-notes.md) are marked there with a link here.
