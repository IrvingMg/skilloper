# Spec: Quiz History on Home

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [API endpoints](../api-endpoints.md)

## Problem Statement

A user's **Attempts** are only visible in the History tab, a flat list of every Attempt across all quizzes. Home shows each **Quiz** with its title, mode and **Collection**, but nothing about how the user has done on it. To answer "have I tried this?", "how did I do last time?" or "what should I work on?" the user has to leave Home and search History.

There is also a mismatch between the docs and the code. The API docs say leaving a practice quiz early marks its Attempt abandoned. The app only does that in exam mode. A practice Attempt stays in progress until the next start of that quiz cleans it up.

## Solution

Each quiz on Home shows its recent history, in the spirit of a CI dashboard showing recent build results:

- A strip of mini bars for the last 5 completed Attempts, oldest to newest. Bar height is the score, and bar colour is its band. The latest score sits next to the strip as a number.
- "Not tried yet" for a quiz without a completed Attempt.
- Tapping the strip opens History filtered to that quiz.

Home also gains a **Last score** filter and two sorts, so the user can find what to work on. The History tab stays.

## User Stories

### Indicator

1. As a user, I want each quiz on Home to show its last 5 completed Attempts as small bars, so that I can see my trend without leaving Home.
2. As a user, I want the latest score shown as a number next to the bars, so that I know exactly where I stand.
3. As a user, I want the bars coloured with the same bands as the results and History screens, so that colours mean the same thing everywhere.
4. As a user with fewer than 5 completed Attempts on a quiz, I want only those bars shown.
5. As a user who never finished a quiz, including one I started and left, I want to see "Not tried yet".
6. As a user who edited a quiz, I want its earlier Attempts still shown, since I know I changed it.
7. As a user, I want to tap the bars to open History showing only that quiz's Attempts.
8. As a user finishing a quiz, I want Home to show the new Attempt when I return.

### Filter and sort

9. As a user, I want to filter Home by **Last score**: All, Not tried, Low (under 60%), Medium (60–79%), High (80% and up), so that I can find quizzes to work on or skip.
10. As a user, I want the Last score filter to combine with search, the Practice/Exam filter and the selected Collection.
11. As a user, I want to sort Home by "Recently played", so that I can pick up where I left off.
12. As a user, I want to sort Home by "Lowest score first", so that the quizzes I'm worst at come first.

### History

13. As a user, I want the History tab kept, so that I can still see everything I did recently across all quizzes.
14. As a user who opened History from a quiz, I want to see which quiz it is filtered to and clear that filter.

### Abandoning

15. As a user leaving a practice quiz early, I want the Attempt marked abandoned, as in exam mode.

## Implementation Decisions

### Bands

- Low: under 60%, Medium: 60–79%, High: 80% and up. These are the bands the app already uses.
- Colours stay as today: High `AppColors.success`, Medium `AppColors.achievement`, Low the current low-score colour.
- The three copies of `_getScoreColor` (results, History, History detail) become one shared helper that the indicator and the filter also use.

### Last score

- A quiz's Last score is the score of its latest completed Attempt, by `completed_at`. Only completed Attempts count. In-progress and abandoned ones are ignored, for the bars, the number, the filter and the sorts.
- Attempts are kept when a quiz is edited, as today. Deleting a quiz or "Reset Quiz History" deletes its Attempts, so the quiz becomes Not tried.

### API

- `GET /quizzes/summaries` adds to each item:
  - `recent_scores`: the scores of up to 5 latest completed Attempts, oldest first. An empty list means Not tried.
  - `last_played_at`: `completed_at` of the latest completed Attempt, or null.
- New query parameter `last_score`: `not_tried` | `low` | `medium` | `high`. Empty means all. Unknown values are refused with the existing validation error.
- New sort values: `played_desc` (Recently played) and `score_asc` (Lowest score first). In both, Not tried quizzes go last, ordered newest first.
- Last score, filtering and sorting are computed in the database query (a subquery on completed Attempts per quiz), so pagination stays correct. Add an index on attempts `(quiz_id, status, completed_at)` if the query needs it.
- `GET /attempts` gains a `quiz_id` filter.
- Update `docs/api-endpoints.md`, including the Attempt tracking table.

### App

- `QuizListItem` shows the strip and number in the bottom-right corner, under the mode chip and on the row of the Collection badges, or "Not tried yet". The strip has no background, so it reads as data rather than a tag. It has to read on narrow screens (< 360 px).
- Tapping the strip opens History with a `quiz_id` filter, shown as a removable chip with the quiz title. Tapping elsewhere on the item still starts the quiz.
- Home's filter becomes one menu with two sections, Mode (Practice, Exam) and Last score. The button shows when either is active. Clear filters resets both.
- Home's sort menu is "Recently added" (default), "Recently played", "Lowest score" and "Title A-Z". See [Card date and sorts](#card-date-and-sorts).
- Home refreshes its list when returning from a quiz.
- Leaving a practice quiz early calls `abandonAttempt`, as exam mode does.

### Card date and sorts

The date on the card is the one the list is sorted by, so the order always makes sense:

- "Recently added" (the default): every card shows "Added 3 days ago" with a clock icon.
- "Recently played", "Lowest score" and "Title A-Z": a played quiz shows "Played yesterday" with a history icon. A Not tried quiz shows "Added …"; in the played sorts it goes last, newest first, which that date explains.
- The relative date is lowercase after the word ("Played today", "Added Jan 15"), without a time.
- "Oldest first" and "Title Z-A" are dropped from Home to keep the menu short. The API keeps `date_asc` and `title_desc`. History's sorts are unchanged.

## Testing Decisions

- API: summaries return `recent_scores` (order, cap at 5, completed only) and `last_played_at`; the `last_score` filter at each band edge (59, 60, 79, 80) and for a quiz with only abandoned Attempts; both new sorts with Not tried last; pagination with a filter; `GET /attempts?quiz_id=`; ownership is unchanged.
- App: `QuizListItem` with 0, 1 and 5+ scores and on a narrow width, showing "Added" by default, "Played" in a played sort and "Added" for a Not tried quiz in a played sort; the shared band helper; the filter menu combining Mode and Last score; practice exit abandons the Attempt.

## Out of Scope

- A pass mark per quiz or per user.
- Marking where a quiz was edited in its history.
- Showing abandoned Attempts in the strip.
- Statistics such as averages, streaks or time spent.
- Removing or redesigning the History tab.
