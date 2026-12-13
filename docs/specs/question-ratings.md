# Spec: Question Ratings

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [Quiz generation from Study Notes](quiz-generation-from-study-notes.md), [Study Notes are not stored](study-notes-are-not-stored.md), [Abuse and cost protection](abuse-and-cost-protection.md)

## Problem Statement

A user can give a **Question** a **Rating** while answering, but the Rating does little afterwards.

- Without generation, a thumbs down is only an icon in the editor. A long quiz gives no quick way to find the questions marked to fix, and a Draft can't be rated while it is reviewed.
- With generation, a thumbs up feeds "generate more" and regenerate on the same quiz only. A thumbs down and its reason are used only when that one question is regenerated. In "generate more" it is treated like any other question to avoid repeating. Nothing carries over to other quizzes, so a user who keeps marking questions "Too easy" gets the same kind of question in every new quiz.
- Four quick reasons don't cover common problems such as a weak explanation, and only one can be picked.
- Saving a new quiz clears every Rating.

## Solution

A Rating is first a **to-fix marker** that works on every quiz, generated or not, and second a **taste signal** for generation.

- The user can rate in play, as now, and in the editor's Questions step.
- A thumbs down takes several quick reasons from a list of eight, plus an optional note.
- A "Needs fixing" filter in the Questions step finds the questions rated down.
- In "generate more", questions rated down are sent with their reasons as examples to avoid.
- A new **Generation preferences** screen holds the user's own instructions for every generation. Its "Learn from my ratings" switch lets Ratings from other quizzes shape generations, and a preview shows exactly what is sent.
- When a question rated down is fixed, its reasons are kept in a small per-user feedback log, so fixing questions doesn't erase what the app learned.

Ratings stay owner-only. Quizzes can't be shared yet.

## User Stories

### Rating

1. As a user in practice mode, I want to rate a question after its explanation is shown, as today.
2. As a user in exam mode, I want to rate questions on the results screen, as today.
3. As a user reviewing a Draft, I want 👍/👎 buttons on every question in the Questions step, so that I can rate a freshly generated quiz in one pass without playing it.
4. As a user giving a thumbs down, I want to pick several quick reasons (Wrong answer, Unclear question, Weak explanation, Too easy, Too hard, Off-topic, Guessable, Duplicate) and add an optional note, so that I can describe a question with more than one problem.
5. As a user, I want a thumbs up to stay a single tap, so that rating good questions takes no effort.
6. As a user, I want questions I rated down to still be asked and scored, with my 👎 visible, so that the quiz behaves the same until I fix them.
7. As a user, I want the Ratings I gave on a new Draft kept when I save it, so that rating during review isn't wasted.
8. As a user, I want a question's Rating cleared when I edit or regenerate it, as today.

### Fixing without generation

9. As a user editing a quiz with questions rated down, I want a "Needs fixing (N)" filter in the Questions step, so that I can find them in a long quiz.
10. As a user with no questions rated down, I don't want to see the filter.

### Generation on the same quiz

11. As a user generating more, I want my thumbs-up questions used as examples, as today.
12. As a user generating more, I want my thumbs-down questions and their reasons sent as examples of what to avoid, so that new questions don't repeat their problems.
13. As a user regenerating a thumbs-down question, I want the reason pre-filled from its quick reasons and note, so that I don't explain twice.

### Generation preferences

14. As a user, I want a "Generation preferences" row on my Profile, so that I can find my generation settings in one place. When I can't generate, the row is shown disabled with the reason ("Premium feature", or "Not available right now" while generation is off).
15. As a user, I want to write instructions sent with every generation (for example "prefer scenario questions, keep explanations short"), so that I can state what I want directly.
16. As a user, I want a "Learn from my ratings" switch, on by default, so that Ratings from my other quizzes shape new generations, including new quizzes.
17. As a user, I want a read-only preview of exactly what my Ratings add to the prompt, so that nothing is sent without my knowing.
18. As a user, I want to clear what was learned from my fixed questions, so that I can start fresh.
19. As a user who turned the switch off, I want the current quiz's own Ratings still used in generate more and regenerate, so that the reason I just gave isn't ignored.
20. As a user, I want the Provider notice to say that my instructions and rating lessons are sent with my notes, so that I know where they go.

## Implementation Decisions

### Quick reasons

- Codes and labels:
  - `wrong_answer`: Wrong answer
  - `unclear_question`: Unclear question
  - `weak_explanation`: Weak explanation
  - `too_easy`: Too easy
  - `too_hard`: Too hard
  - `off_topic`: Off-topic
  - `guessable`: Guessable
  - `duplicate`: Duplicate
- The dialog shows short help under each label: "the marked answer is incorrect", "hard to understand", "unclear, not useful or just repeats the answer", "not in my notes or not what I'm studying", "the answer is obvious from the options", "too close to another question".
- Several can be picked. The note stays optional, up to the current reason limit.
- The dialog is used in play, on the results screen and in the editor.

### Data

- Question: `rating` (`up` | `down` | null) stays. `rating_reason` becomes `rating_note` (nullable text). New `rating_reasons` holds a list of codes. Both are used only with `down`. Existing reason text stays as the note. No backfill (v0.x).
- New **feedback log** per user. Each entry holds the reason codes, the note and the date, not the question.
  - An entry is written when a question rated down is edited or regenerated and the quiz is saved. Removing or changing a Rating writes nothing.
  - The log keeps the last 200 entries per user.
  - It survives deleting the quiz and is deleted with the account. "Reset Quiz History" doesn't touch it.
- User gains `generation_instructions` (text, up to 1,000 characters, empty by default) and `learn_from_ratings` (boolean, default true).

### API

- `PUT /quizzes/:id/questions/:qid/rating` takes `{rating, reasons?, note?}`. Unknown codes are refused with `INVALID_RATING`.
- `PUT /quizzes/:id` and `POST /quizzes` accept `rating`, `rating_reasons` and `rating_note` per question. `POST /quizzes` no longer clears them. To know which questions were fixed, `PUT /quizzes/:id` compares the old questions with the questions sent back without a Rating, and writes the feedback log entries.
- The edit, attempt and results views return `rating_reasons` and `rating_note`.
- `POST /generations` `questions` carry `rating_reasons` and `rating_note`. The `reason` for regenerate stays free text: the app builds it from the codes and the note.
- `GET /users/me/generation-preferences` returns `{instructions, learn_from_ratings, preview}`, where `preview` is the text the Ratings section would add to the prompt.
- `PUT /users/me/generation-preferences` takes `{instructions, learn_from_ratings}`.
- `DELETE /users/me/feedback-log` empties the feedback log.
- The preferences endpoints are refused when the user may not generate.

### Prompt

The user message gains these sections:

- **Instructions from the user**: the saved instructions, on every kind of Generation.
- **Questions the user disliked**: on "generate more" and regenerate, the current quiz's questions rated down, each with its reasons and note, with the instruction "Don't write questions with these problems." They are no longer also listed under existing questions.
- **What the user usually dislikes**: only when `learn_from_ratings` is on. It holds counts of each reason code across the user's current Ratings in other quizzes and the feedback log (for example "Too easy ×7, Weak explanation ×3"), then the last 10 notes, newest first, labelled "Written about specific questions; take only the general lesson."
- **Questions the user liked in other quizzes**: only when `learn_from_ratings` is on. Up to 5 thumbs-up questions from other quizzes: from the same collection first (when the quiz or new Draft has one), then from any quiz, newest first.

New input-cap priority (replaces the order in [Abuse and cost protection](abuse-and-cost-protection.md)):

1. Study Notes, focus and instructions
2. The question being replaced and the reason
3. The current quiz's thumbs-up questions
4. The current quiz's thumbs-down questions
5. Other existing questions, newest first
6. What the user usually dislikes
7. Liked questions from other quizzes

The refusal check (over the cap even with every question left out) counts the instructions, and its message names them.

The generation prompt (`internal/generator/prompt.md`) explains the new sections. The copy-paste prompts (`docs/quiz-generation-prompt.md` and the import help screen) have no Ratings and stay as they are.

### App

- **Rating bar** (play, results): the reasons dialog becomes multi-select chips with help text, plus the note.
- **Questions step**: every question card shows outlined 👍/👎 buttons, filled once rated, which replace today's rated-only icon. Tapping 👎 opens the reasons dialog. Tapping a filled button removes the Rating. A "Needs fixing (N)" filter chip appears above the list when N > 0.
- **Regenerate dialog**: pre-fills the reason as "Unclear question, Weak explanation: {note}".
- **Profile → Generation preferences** (always shown; disabled with a lock and the reason when the user can't generate):
  - the instructions field with a character counter
  - the "Learn from my ratings" switch
  - the preview, shown when the switch is on
  - "Clear learned feedback", with a confirmation dialog
- **Provider notice**: "Your notes, your generation instructions and what you've told us through Ratings are sent to {Provider} to write the questions. Skilloper doesn't store your notes."

## Testing Decisions

- **Seam A (API router over HTTP, fake generator):**
  - setting a Rating with several codes and a note; unknown codes are refused
  - `POST /quizzes` keeps Ratings
  - `PUT /quizzes/:id` writes feedback log entries only for questions rated down that come back without a Rating, and caps the log at 200
  - deleting a quiz keeps the log; deleting the account removes it
  - the preferences endpoints, including refusal for users who may not generate
  - the fake generator receives the instructions, disliked questions with reasons, reason counts, notes and liked questions from other quizzes, and none of what comes from other quizzes when the switch is off
  - the input cap drops sections in the priority order above
- **Seam B (Flutter Draft model):** reasons and notes survive `toJson`, the "Needs fixing" count, and clearing reasons on edit.
- **Seam C (providers):** the request carries the new sections.

## Out of Scope

- Ratings from people other than the owner, until quizzes can be shared.
- Badges on quiz cards, "marked to fix" lines on results, skipping or not scoring questions rated down.
- Regenerating all thumbs-down questions at once.
- Reasons on a thumbs up.
- Other preferences (default count, max options) on the Generation preferences screen.

## Further Notes

- Update `GLOSSARY.md` (Rating: several reasons and a note), `docs/api-endpoints.md` and the input-cap section of [Abuse and cost protection](abuse-and-cost-protection.md) when this ships.
- The superseded Ratings parts of [Quiz generation from Study Notes](quiz-generation-from-study-notes.md) are marked there with a link here.
