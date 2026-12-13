# API Endpoints Reference

Base URL: `http://localhost:8080/api/v1`

## Authentication

The API uses JWT (JSON Web Token) authentication with refresh tokens for session management.

**Token Strategy:**
- **Access Token**: Short-lived JWT (1 hour default), included in `Authorization` header
- **Refresh Token**: Long-lived opaque token (7 days default), used to obtain new access tokens

```
Authorization: Bearer <access_token>
```

**Automatic Token Refresh:**
When an access token expires, use the refresh token to obtain a new token pair without re-authenticating. The client should automatically retry failed 401 requests after refreshing.

### Public Endpoints
- `GET /health` - Health check
- `GET /registration` - Registration mode
- `POST /users` - Register
- `POST /sessions` - Login
- `POST /sessions/refresh` - Refresh tokens

### Protected Endpoints (require authentication)
All other endpoints require a valid JWT token:
- `GET /users/me` - Get current user
- `PUT /users/me/password` - Update password
- `POST /users/me/history-clearance` - Clear quiz history
- `POST /users/me/deletion` - Delete account
- `GET`/`PUT /users/me/generation-preferences`, `DELETE /users/me/feedback-log` - Generation preferences
- `DELETE /sessions` - Logout
- All quiz endpoints (`/quizzes/*`)
- All attempt endpoints (`/attempts/*`)
- All generation endpoints (`/generations/*`)
- Answer validation (`POST /answers`)
- Admin only: `GET /users`, `PATCH /users/{id}`, `/invites`, `GET`/`PATCH /settings`

## Endpoints

### System

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/registration` | Which signup the server allows: `{"mode": "invite"}`, `open` or `closed` |
| `POST` | `/users` | Create user account (register) |
| `GET` | `/users/me` | Get current user info (protected) |
| `PUT` | `/users/me/password` | Update password (protected) |
| `POST` | `/users/me/history-clearance` | Clear quiz history (protected) |
| `POST` | `/users/me/deletion` | Delete account (protected) |
| `POST` | `/sessions` | Create session (login) |
| `POST` | `/sessions/refresh` | Refresh access token |
| `DELETE` | `/sessions` | Destroy session (logout, protected) |

### Users (Admin)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/users` | List all users with `is_admin` and `plan` |
| `PATCH` | `/users/{id}` | Set a user's Plan: `{"plan": "premium"}` |
| `POST` | `/invites` | Create an Invite: `{"plan": "premium"}` (`free` when omitted) |
| `GET` | `/invites` | List pending Invites, newest first |
| `POST` | `/invites/{id}/revocation` | Revoke a pending Invite |
| `GET` | `/settings` | Read the Server settings |
| `PATCH` | `/settings` | Change some Server settings |

Non-admins get `403` with code `ADMIN_REQUIRED`.

### Quizzes

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/quizzes/summaries` | Get paginated quiz summaries |
| `POST` | `/quizzes` | Create quiz (JSON body) or import from file (multipart/form-data) |
| `POST` | `/quizzes?dry_run=true` | Validate a JSON body or import file and return the Draft without saving |
| `GET` | `/quizzes/{id}` | Get a quiz. `?view=edit` adds correct answers, alternative questions, extra wrong answers and option wordings |
| `PUT` | `/quizzes/{id}` | Update quiz |
| `DELETE` | `/quizzes/{id}` | Delete quiz |
| `POST` | `/quizzes/bulk-delete` | Bulk delete multiple quizzes |
| `PUT` | `/quizzes/{id}/questions/{qid}/rating` | Set a question's Rating (owner only) |
| `DELETE` | `/quizzes/{id}/questions/{qid}/rating` | Clear a question's Rating (owner only) |

**Ownership:** Quizzes are private to the user who created them. Users can only list, view, update, and delete their own quizzes. Admins can access all quizzes. Attempting to access another user's quiz returns `403 Forbidden` with code `NOT_QUIZ_OWNER`.

### Collections (Protected)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/collections` | Get paginated collection summaries |
| `GET` | `/collections/flat` | Get all collections as flat list with full paths |
| `GET` | `/collections/{id}` | Get specific collection |
| `POST` | `/collections` | Create collection |
| `PUT` | `/collections/{id}` | Update collection |
| `DELETE` | `/collections/{id}` | Delete collection (quizzes become uncategorized) |
| `PATCH` | `/quizzes/{id}/collection` | Set or remove quiz's collection |
| `POST` | `/quizzes/bulk-collection` | Bulk update collection for multiple quizzes |

**Ownership:** Collections are private to the user who created them. Admins can access all collections.

**Subcollections:** Collections support hierarchical organization via `parent_id`. A collection can have a parent collection, creating a tree structure.

### Quiz Attempts (Protected)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/attempts` | Create a quiz attempt (in_progress status) |
| `PATCH` | `/attempts/{id}` | Update attempt status (complete or abandon) |
| `GET` | `/attempts` | Get paginated attempt history for current user |
| `GET` | `/attempts/{id}` | Get specific attempt with answers |

### Generations (Protected)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/generations` | Start a Generation (returns `202`, runs in the background) |
| `GET` | `/generations` | List your Generations, most recent first (filters: `kind`, `status`, `saved`) |
| `GET` | `/generations/quota` | How many questions you can still generate in the last 24 hours |
| `GET` | `/generations/{id}` | Get a Generation's status and, once completed, its Draft |
| `DELETE` | `/generations/{id}` | Discard a finished Generation |

Generations are private to their owner; other users get `404`.

### Answers (Practice Mode)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/answers` | Submit answer for immediate feedback |

### Pagination Parameters

The endpoints `/quizzes/summaries`, `/attempts`, and `/collections` support pagination, filtering, and sorting:

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `limit` | int | 20 | Items per page (max 100) |
| `offset` | int | 0 | Items to skip |
| `search` | string | "" | Search in title (case-insensitive) |
| `type` | string | "" | Filter by type: `practice` or `exam` |
| `sort` | string | `date_desc` | Sort order (see below) |

**Additional quiz parameters (`/quizzes/summaries`):**
| Parameter | Type | Description |
|-----------|------|-------------|
| `collection_id` | int | Only quizzes in this collection or its descendants |
| `last_score` | string | Filter by Last score: `not_tried`, `low` (under 60%), `medium` (60–79%) or `high` (80% and up). Empty means all; any other value is refused with `INVALID_PAGINATION_PARAMS` |

**Additional attempt parameters (`/attempts`):**
| Parameter | Type | Description |
|-----------|------|-------------|
| `quiz_id` | int | Only Attempts at this quiz |

#### Sort Options

**For quizzes (`/quizzes/summaries`):**
| Value | Description |
|-------|-------------|
| `date_desc` | Newest first (default) |
| `date_asc` | Oldest first |
| `title_asc` | Title A-Z |
| `title_desc` | Title Z-A |
| `played_desc` | Recently played: latest completed Attempt first |
| `score_asc` | Lowest Last score first |

In `played_desc` and `score_asc`, Not tried quizzes go last, newest first.

**For attempts (`/attempts`):**
| Value | Description |
|-------|-------------|
| `date_desc` | Newest first (default) |
| `date_asc` | Oldest first |
| `score_desc` | Highest score first |
| `score_asc` | Lowest score first |
| `title_asc` | Quiz title A-Z |
| `title_desc` | Quiz title Z-A |

**For collections (`/collections`):**
| Value | Description |
|-------|-------------|
| `date_desc` | Newest first (default) |
| `date_asc` | Oldest first |
| `name_asc` | Name A-Z |
| `name_desc` | Name Z-A |

**Additional collection parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `parent_id` | int | Filter by parent collection (omit to get root-level collections) |

#### Attempt Tracking Behavior

Both practice and exam modes create attempts at quiz start to ensure consistent randomization:

| Mode | On Quiz Start | On Quiz Exit | On Quiz Complete |
|------|---------------|--------------|------------------|
| **Practice** | Attempt created (in_progress) | Calls `PATCH /attempts/:id` with no answers (marks as abandoned) | Complete attempt |
| **Exam** | Attempt created (in_progress) | Calls `PATCH /attempts/:id` with no answers (marks as abandoned) | Complete attempt |

- **Both modes**: Attempts are created at start to lock in randomized question and option text. The `displayed_questions` in the response contains the exact text to show the user.
- **Abandoning**: Exiting early marks the attempt as `abandoned` in both modes. An attempt left without either call stays `in_progress` until a start of that quiz more than 24 hours later marks it `abandoned`.
- **Last score**: Only `completed` attempts count towards a quiz's `recent_scores`, `last_played_at`, the `last_score` filter and the history sorts.

## Usage Examples

### Health Check
```bash
curl http://localhost:8080/api/v1/health
```

### Registration Mode
```bash
curl http://localhost:8080/api/v1/registration
```

```json
{"mode": "invite"}
```

Public. The registration mode [Server setting](#server-settings-admin) decides it: `invite` (the default) needs an Invite code, `open` lets anyone sign up, `closed` refuses all signups. The app uses it to show the Invite field or hide the register link.

### Register User

**Validation Requirements:**
- Username: 6-30 characters, alphanumeric and underscore only (stored lowercase)
- Password: 15-72 bytes (72 ASCII characters, fewer for accented or non-Latin ones), any characters. No mix of character types is required. A common password, or one equal to the username or to "skilloper" ignoring case, is refused with `COMMON_PASSWORD`. Too short or too long gets `INVALID_PASSWORD`. The same rules apply to Update Password; login never checks them, so passwords set under older rules keep working
- `invite_code`: required in `invite` mode. Matched ignoring case, dashes and spaces

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username": "john_doe", "password": "plum orchard lantern quietly", "invite_code": "K7MQ-4XRT-9WHN"}'
```

- In `invite` mode a missing, wrong, used, expired or revoked code gets `INVALID_INVITE` (400), checked before anything else. The account gets the Invite's Plan, and the Invite is used only if the account is created, so a failed signup (for example `USERNAME_TAKEN`) leaves the code valid.
- In `open` mode `invite_code` is ignored and the account is Free.
- In `closed` mode every signup gets `REGISTRATION_CLOSED` (403).

Response (includes tokens for immediate login):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4...",
  "expires_in": 3600,
  "refresh_token_expires_in": 604800,
  "user": {
    "id": 1,
    "username": "john_doe",
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

**Response Fields:**
- `token` - JWT access token for API authentication
- `refresh_token` - Opaque token for obtaining new access tokens
- `expires_in` - Access token validity in seconds (3600 = 1 hour)
- `refresh_token_expires_in` - Refresh token validity in seconds (604800 = 7 days default)

### Login
```bash
curl -X POST http://localhost:8080/api/v1/sessions \
  -H "Content-Type: application/json" \
  -d '{"username": "john_doe", "password": "mypassword123"}'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4...",
  "expires_in": 3600,
  "refresh_token_expires_in": 604800,
  "user": {
    "id": 1,
    "username": "john_doe",
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

### Refresh Tokens

Use this endpoint to obtain a new access token when the current one expires. This allows users to stay logged in without re-entering credentials.

```bash
curl -X POST http://localhost:8080/api/v1/sessions/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4..."}'
```

Response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "bmV3IHJlZnJlc2ggdG9rZW4...",
  "expires_in": 3600,
  "refresh_token_expires_in": 604800
}
```

**Token Rotation:** Each refresh returns a new refresh token. The previous refresh token is immediately revoked. This limits the window of opportunity if a token is compromised.

**Security:** If a revoked refresh token is used (indicating potential theft), all tokens in that session family are revoked, requiring re-authentication.

### Get Current User
```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <token>"
```

The response includes `plan`, `free` or `premium`, which is always `premium` for admins. When the user is Premium and generation is available (`GENERATION_API_KEY` is set), it also includes `generation_provider`, the Provider's display name (`OpenAI` or `Anthropic`), so the app can say where Study Notes are sent. It always includes `max_generation_questions` and `max_study_notes_kb`, the current [Server settings](#server-settings-admin), so the app can show the limits; the server enforces them itself. The `user` in the `POST /sessions` and `POST /users` responses carries the same fields.

### List Users (Admin)
```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <admin-token>"
```

**Response:**
```json
[
  {"id": 2, "username": "alice_user", "is_admin": false, "plan": "free", "created_at": "..."}
]
```

`plan` is the effective Plan: admins are listed as `premium` whatever is stored.

### Set Plan (Admin)
```bash
curl -X PATCH http://localhost:8080/api/v1/users/2 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{"plan": "premium"}'
```

`plan` must be `free` or `premium` (`INVALID_PLAN`). Setting an admin's Plan is stored but has no effect while they are an admin.

### Invites (Admin)
```bash
curl -X POST http://localhost:8080/api/v1/invites \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{"plan": "premium"}'
```

**Response (201):**
```json
{"id": 4, "code": "K7MQ-4XRT-9WHN", "plan": "premium", "created_at": "...", "expires_at": "..."}
```

- An Invite is a 12-character code without look-alike characters, shown as `XXXX-XXXX-XXXX`. It works once and expires after the Invite expiry [Server setting](#server-settings-admin) in force when it was created (48 hours by default). The app's signup link is `/register?invite=CODE`.
- `GET /invites` lists pending Invites (not used, expired or revoked) in the same shape.
- `POST /invites/{id}/revocation` revokes a pending Invite: `204`, or `INVITE_NOT_FOUND` (404) when there is no pending Invite with that ID.
- Used, expired and revoked Invites are kept with who created them and which account used them. Deleting that account clears the link to it.

### Server Settings (Admin)
```bash
curl http://localhost:8080/api/v1/settings \
  -H "Authorization: Bearer <admin-token>"

curl -X PATCH http://localhost:8080/api/v1/settings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{"daily_question_quota": 50, "registration_mode": "open"}'
```

**Response (both):**
```json
{
  "provider": "Anthropic",
  "model": "claude-opus-5-5",
  "daily_question_quota": 100,
  "max_generation_questions": 30,
  "max_study_notes_kb": 100,
  "registration_mode": "invite",
  "invite_expiry_hours": 48,
  "generation_available": true
}
```

| Field | Default | Allowed |
|-------|---------|---------|
| `model` | The Provider's default | Any model the Provider accepts for the key; an empty string means the default |
| `daily_question_quota` | `100` | 0 to 10000; 0 lets only admins generate |
| `max_generation_questions` | `30` | 1 to 100 |
| `max_study_notes_kb` | `100` | 1 to 500; the whole prompt is capped at this plus 50 KB |
| `registration_mode` | `invite` | `invite`, `open` or `closed` |
| `invite_expiry_hours` | `48` | 1 to 720; existing Invites keep their expiry |

- `provider` and `generation_available` are read-only: the Operator sets the Provider with `GENERATION_PROVIDER`, and Generation is available while `GENERATION_API_KEY` is set.
- `PATCH` takes any subset of the fields. Every field is checked before anything is saved, so one invalid field changes nothing: `INVALID_SETTING` (400) names the field and its range.
- A new `model` is first looked up at the Provider with the configured key, then sent a one-line request with the settings a Generation uses (structured output, and for Anthropic the effort level) and an output cap of 16 tokens; a reply cut off at the cap counts as accepted. If the Provider refuses either, nothing is saved and `INVALID_MODEL` (400) carries the Provider's message. Without `GENERATION_API_KEY` a new model can't be checked and is refused the same way.
- Changes apply from the next request. Running Generations finish with the settings they started with.

### Logout
```bash
curl -X DELETE http://localhost:8080/api/v1/sessions \
  -H "Authorization: Bearer <token>"
```

### Update Password
```bash
curl -X PUT http://localhost:8080/api/v1/users/me/password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"current_password": "plum orchard lantern quietly", "new_password": "copper kettle on the windowsill"}'
```

Response (includes new token since password change invalidates old tokens):
```json
{
  "message": "Password updated successfully",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Clear Quiz History
```bash
curl -X POST http://localhost:8080/api/v1/users/me/history-clearance \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"password": "plum orchard lantern quietly"}'
```

Response:
```json
{
  "message": "Quiz history cleared successfully",
  "deleted_count": 15
}
```

### Delete Account
```bash
curl -X POST http://localhost:8080/api/v1/users/me/deletion \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"password": "plum orchard lantern quietly"}'
```

Response:
```json
{
  "message": "Account deleted successfully"
}
```

### Get Quiz Summaries
```bash
# Basic request (returns first 20 items)
curl http://localhost:8080/api/v1/quizzes/summaries \
  -H "Authorization: Bearer <token>"

# With pagination and filters
curl "http://localhost:8080/api/v1/quizzes/summaries?limit=10&offset=0&search=javascript&type=practice" \
  -H "Authorization: Bearer <token>"

# Quizzes to work on: Low Last score, worst first
curl "http://localhost:8080/api/v1/quizzes/summaries?last_score=low&sort=score_asc" \
  -H "Authorization: Bearer <token>"
```

Response:
```json
{
  "data": [
    {
      "id": 1,
      "title": "JavaScript Basics",
      "description": "Learn JS fundamentals",
      "type": "practice",
      "max_options": 4,
      "question_count": 10,
      "collection_id": 2,
      "collection_name": "Web Development",
      "collection_ancestors": [
        {"id": 1, "name": "Programming"}
      ],
      "created_at": "2025-01-15T10:00:00Z",
      "updated_at": "2025-01-15T10:00:00Z",
      "recent_scores": [45, 60, 85],
      "last_played_at": "2025-01-20T18:30:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 25,
    "has_more": true
  }
}
```

**Quiz summary fields:**
- `collection_id`: ID of the quiz's collection (null if uncategorized)
- `collection_name`: Name of the quiz's collection
- `collection_ancestors`: Parent collections from root to parent (for nested collections)
- `recent_scores`: Scores of the requesting user's up to 5 latest completed Attempts at the quiz, oldest first; the last one is the Last score. Empty means Not tried
- `last_played_at`: `completed_at` of the latest completed Attempt, or null

### Import Quiz from File

Supports JSON format. Maximum file size: **10 MB**.

Use `POST /quizzes` with `multipart/form-data` Content-Type:

```bash
# JSON file (simple or internal format)
curl -X POST http://localhost:8080/api/v1/quizzes \
  -H "Authorization: Bearer <token>" \
  -F "file=@quiz.json"
```

See [quiz-schema.md](quiz-schema.md) for all supported formats and limits.

The `title`, `description`, `type` and `max_options` query parameters are no longer accepted; those values come from the file.

### Create Quiz

```bash
curl -X POST http://localhost:8080/api/v1/quizzes \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "title": "Networking",
    "type": "practice",
    "max_options": 4,
    "collection_id": 3,
    "generation_id": 12,
    "questions": [{"question": "Transport protocol?", "options": ["HTTP", "TCP"], "correct_answers": [1]}]
  }'
```

- `collection_id` (optional): put the new quiz in one of your collections.
- `generation_id` (optional): the completed `new` Generation the Draft came from. It is marked `saved` so Resume no longer offers it; nothing is copied from it. Errors: `GENERATION_NOT_FOUND`, `GENERATION_NOT_COMPLETED`, `GENERATION_ALREADY_SAVED`.

Ratings sent with each question (`rating`, `rating_reasons`, `rating_note`) are kept, so Ratings given while reviewing a Draft survive saving it.

### Dry Run (Preview an Import or Draft)

`POST /quizzes?dry_run=true` accepts the same inputs as `POST /quizzes` (a multipart file in either import format, or a JSON body), runs the same conversion and validation, and returns `200` with the quiz shaped like `GET /quizzes/{id}?view=edit`, without any `id`. Nothing is saved.

```bash
curl -X POST "http://localhost:8080/api/v1/quizzes?dry_run=true" \
  -H "Authorization: Bearer <token>" \
  -F "file=@quiz.json"
```

**Response:**
```json
{
  "title": "Networking",
  "description": "",
  "type": "practice",
  "max_options": 4,
  "questions": [
    {"question_type": "single_choice", "question": "Transport protocol?", "options": ["HTTP", "TCP"], "correct_answers": [1], "rating": null, "rating_reasons": [], "rating_note": null}
  ]
}
```

### Get Specific Quiz
```bash
curl http://localhost:8080/api/v1/quizzes/1 \
  -H "Authorization: Bearer <token>"
```

Each question includes its `rating` (`"up"`, `"down"` or `null`), its `rating_reasons` (a list of reason codes) and its `rating_note`, in both the play and edit views.

### Update Quiz
```bash
curl -X PUT http://localhost:8080/api/v1/quizzes/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d @updated-quiz.json
```

Saving replaces all questions (question IDs change). To keep Ratings, send `rating`, `rating_reasons` and `rating_note` with each question; omit them to clear a Rating.

A question rated `down` before the save whose content no longer appears, matched with a new question sent back without a Rating, counts as fixed (edited or regenerated): its reasons and note are added to the owner's feedback log (see [Generation Preferences](#generation-preferences)). Removing a question, or removing or changing a Rating alone, adds nothing.

### Rate a Question

Owner only. Works during an attempt, since question IDs are stable until the quiz is saved.

```bash
curl -X PUT http://localhost:8080/api/v1/quizzes/1/questions/7/rating \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"rating": "down", "reasons": ["too_easy", "weak_explanation"], "note": "just restates the answer"}'

curl -X DELETE http://localhost:8080/api/v1/quizzes/1/questions/7/rating \
  -H "Authorization: Bearer <token>"
```

`rating` is `up` or `down`. `reasons` and `note` (max 500 characters) are kept only with `down`. Reason codes: `wrong_answer`, `unclear_question`, `weak_explanation`, `too_easy`, `too_hard`, `off_topic`, `guessable`, `duplicate`. Errors: `INVALID_RATING` (also for an unknown reason code), `RATING_NOTE_TOO_LONG`, `NOT_QUIZ_OWNER`, `QUESTION_NOT_FOUND`.

Attempt results (`PATCH /attempts/{id}`, `GET /attempts/{id}`) include each answer's current question `rating`, `rating_reasons` and `rating_note` (`null` and `[]` if the question was since replaced).

### Generate a Quiz from Study Notes

Requires `GENERATION_API_KEY` to be set on the server and the Premium Plan (admins, or users an admin set to Premium with `PATCH /users/{id}`). Study Notes are sent to the Provider set by `GENERATION_PROVIDER` (OpenAI or Anthropic). Skilloper doesn't store them: every Generation carries them in `study_notes`, and the server holds them only in memory while the Provider call runs.

```bash
# New quiz
curl -X POST http://localhost:8080/api/v1/generations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"kind": "new", "title": "Networking", "type": "practice", "study_notes": "# TCP\n...", "question_count": 10, "focus": "only chapter 3", "max_options": 4}'

# More questions for a Draft (saved or not), from its current questions
  -d '{"kind": "more", "study_notes": "# TCP\n...", "max_options": 4, "question_count": 5, "focus": "handshakes",
       "questions": [{"question": "...", "options": ["a", "b"], "correct_answers": [0], "rating": "up"}]}'

# Replace one question (send its current content, internal format)
  -d '{"kind": "regenerate", "study_notes": "# TCP\n...", "max_options": 4, "questions": [...],
       "question": {"question": "...", "options": ["a", "b"], "correct_answers": [0]}, "reason": "unclear"}'
```

- `kind` is required: `new`, `more` or `regenerate` (`INVALID_GENERATION_KIND`).
- `questions` (more and regenerate) are the Draft's current questions in the internal format, each with its `rating`, `rating_reasons` and `rating_note` as `PUT /quizzes/{id}` takes them. Questions rated `up` are sent to the Provider as liked examples, questions rated `down` with their reasons and note as examples to avoid, and the rest as questions not to repeat. It may be empty, and holds at most 100 questions (`TOO_MANY_QUESTIONS`).
- `reason` (regenerate) stays free text; the app builds it from the question's reasons and note.
- `quiz_id` (optional): the saved quiz being edited. `collection_id` (optional): a new Draft's collection. They decide which Ratings come from "other quizzes" and which collection's liked questions come first. Errors: `QUIZ_NOT_FOUND`, `NOT_QUIZ_OWNER`, `COLLECTION_NOT_FOUND`, `NOT_COLLECTION_OWNER`.
- Every Generation also carries the user's saved generation instructions. With `learn_from_ratings` on, it carries what the user usually dislikes (reason counts and the last 10 notes, from Ratings on other quizzes and the feedback log) and up to 5 thumbs-up questions from other quizzes (same collection first, then newest).

**Response (`202`):** `{"id": 12, "kind": "new", "status": "pending", ...}`

Poll `GET /generations/12`:
```json
{
  "id": 12,
  "kind": "new",
  "status": "completed",
  "draft": {"title": "", "type": "practice", "max_options": 4, "questions": [...]},
  "question_count": 10,
  "dropped_count": 1,
  "images_stripped": false,
  "saved": false,
  "created_at": "..."
}
```

- `status`: `pending`, `completed` or `failed` (with `error`). A failed Generation counts against the quota if the Provider replied (no valid questions, output limit reached, refusal). It doesn't if no reply arrived (network error, Provider outage, server restart).
- For a new quiz, the optional `title`, `description` and `type` are kept in the Draft so the app can resume it. `focus` and `reason` are limited to 500 characters (`FOCUS_TOO_LONG`, `REASON_TOO_LONG`).
- `draft`: same shape as the dry-run response. Nothing is saved until you create or update the quiz. For more and regenerate, only `max_options` and `questions` are filled.
- `dropped_count`: generated questions that failed validation and were removed. If none are valid, the Generation fails.
- `images_stripped`: Markdown/HTML images and base64 data URIs were removed from the Study Notes; only text is used.

Resume the latest unsaved new-quiz Draft with `GET /generations?kind=new&status=completed&saved=false` (the list omits drafts; fetch one by ID) and discard one with `DELETE /generations/{id}` (refused with `GENERATION_PENDING` while running). Discarding clears the Draft and hides the Generation, but its questions still count against the daily quota.

**Rules checked on create:**

| Code | Status | When |
|------|--------|------|
| `GENERATION_DISABLED` | 503 | No Provider API key is set on the server |
| `PREMIUM_REQUIRED` | 403 | User is on the Free Plan |
| `GENERATION_ALREADY_PENDING` | 409 | User already has a Generation running |
| `STUDY_NOTES_REQUIRED` | 400 | Empty Study Notes |
| `STUDY_NOTES_TOO_LARGE` | 400 | Study Notes over the Max Study Notes size Server setting (after removing images) |
| `GENERATION_INPUT_TOO_LARGE` | 400 | Study Notes, focus, generation instructions and the question being replaced are over the Max Study Notes size plus 50 KB on their own. Otherwise parts are left out to fit, lowest priority first: liked questions from other quizzes, then what the user usually dislikes, then the quiz's other questions (oldest first), its thumbs-down questions, its thumbs-up questions |
| `INVALID_GENERATION_KIND` | 400 | `kind` missing or not `new`, `more` or `regenerate` |
| `INVALID_QUESTION`, `TOO_MANY_ALTERNATIVE_QUESTIONS`, `TOO_MANY_EXTRA_WRONG_ANSWERS`, `OPTION_WORDINGS_LENGTH` | 400 | The `question` to regenerate or one of `questions` is over the [question limits](quiz-schema.md#limits) |
| `TOO_MANY_QUESTIONS` | 400 | `questions` holds more than the per-quiz limit |
| `INVALID_QUESTION_COUNT` | 400 | `question_count` not between 1 and the Max questions per Generation Server setting |
| `GENERATION_QUOTA_EXCEEDED` | 429 | Requested questions exceed what's left of the Quota Server setting (sum over counted Generations in the last 24 hours; admins unlimited) |

Generations interrupted by a server restart are marked failed at startup. Generations older than 7 days are deleted.

### Get Generation Quota
```bash
curl http://localhost:8080/api/v1/generations/quota \
  -H "Authorization: Bearer $TOKEN"
```

```json
{"unlimited": false, "limit": 100, "used": 40, "remaining": 60, "next_available_at": "2026-12-11T09:30:00Z"}
```

- The quota is a rolling 24-hour window over counted Generations (completed ones, and failed ones the Provider replied to), saved or not, discarded ones included. `next_available_at` is when the oldest counted Generation leaves the window, freeing its questions; it is omitted when nothing is used.
- Admins get `{"unlimited": true}` with no other fields.
- Refused with `GENERATION_DISABLED` or `PREMIUM_REQUIRED`, like `POST /generations`.

### Generation Preferences

```bash
curl http://localhost:8080/api/v1/users/me/generation-preferences \
  -H "Authorization: Bearer $TOKEN"

curl -X PUT http://localhost:8080/api/v1/users/me/generation-preferences \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"instructions": "Prefer scenario questions, keep explanations short.", "learn_from_ratings": true}'

curl -X DELETE http://localhost:8080/api/v1/users/me/feedback-log \
  -H "Authorization: Bearer $TOKEN"
```

```json
{"instructions": "Prefer scenario questions, keep explanations short.", "learn_from_ratings": true, "preview": "## What The User Usually Dislikes\n\n..."}
```

- `instructions` (up to 1,000 characters, `INSTRUCTIONS_TOO_LONG`) are sent with every Generation. `learn_from_ratings` (default `true`) lets Ratings from other quizzes shape Generations; the current quiz's own Ratings are always used.
- `preview` is the text the user's Ratings add to the prompt for a new quiz: what they usually dislike and their liked questions from other quizzes.
- The feedback log keeps the reasons and note of each thumbs-down question that was fixed (not the question), the last 200 per user. It survives deleting the quiz and clearing quiz history, and is deleted with the account. `DELETE /users/me/feedback-log` empties it (`204`).
- Refused with `GENERATION_DISABLED` or `PREMIUM_REQUIRED`, like `POST /generations`.

### Delete Quiz
```bash
curl -X DELETE http://localhost:8080/api/v1/quizzes/1 \
  -H "Authorization: Bearer <token>"
```

### Get Collections
```bash
# Basic request
curl http://localhost:8080/api/v1/collections \
  -H "Authorization: Bearer <token>"

# With filters
curl "http://localhost:8080/api/v1/collections?search=go&sort=name_asc" \
  -H "Authorization: Bearer <token>"

# Get subcollections of a specific collection
curl "http://localhost:8080/api/v1/collections?parent_id=1" \
  -H "Authorization: Bearer <token>"
```

Response:
```json
{
  "data": [
    {
      "id": 1,
      "parent_id": null,
      "name": "Go Fundamentals",
      "quiz_count": 5,
      "total_quiz_count": 12,
      "child_count": 2,
      "ancestors": [],
      "created_at": "2025-01-15T10:00:00Z",
      "updated_at": "2025-01-15T10:00:00Z"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "total_count": 1,
    "has_more": false
  }
}
```

**Collection fields:**
- `quiz_count`: Number of quizzes directly in this collection
- `total_quiz_count`: Total quizzes including all descendants
- `child_count`: Number of direct subcollections
- `ancestors`: Breadcrumb chain from root to parent (for nested collections)

### Create Collection
```bash
curl -X POST http://localhost:8080/api/v1/collections \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name": "Go Fundamentals"}'

# With parent (subcollection)
curl -X POST http://localhost:8080/api/v1/collections \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name": "Concurrency", "parent_id": 1}'
```

### Update Collection
```bash
curl -X PUT http://localhost:8080/api/v1/collections/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name": "Go Basics"}'
```

### Delete Collection
```bash
curl -X DELETE http://localhost:8080/api/v1/collections/1 \
  -H "Authorization: Bearer <token>"
```

**Note:** Deleting a collection does not delete its quizzes. Quizzes become uncategorized (`collection_id` set to null).

### Set Quiz Collection
```bash
# Move quiz to a collection
curl -X PATCH http://localhost:8080/api/v1/quizzes/1/collection \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"collection_id": 1}'

# Remove quiz from collection
curl -X PATCH http://localhost:8080/api/v1/quizzes/1/collection \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"collection_id": null}'
```

### Bulk Update Quiz Collection
```bash
# Move multiple quizzes to a collection
curl -X POST http://localhost:8080/api/v1/quizzes/bulk-collection \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"quiz_ids": [1, 2, 3], "collection_id": 1}'

# Remove multiple quizzes from collection
curl -X POST http://localhost:8080/api/v1/quizzes/bulk-collection \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"quiz_ids": [1, 2, 3], "collection_id": null}'
```

### Bulk Delete Quizzes
```bash
curl -X POST http://localhost:8080/api/v1/quizzes/bulk-delete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"quiz_ids": [1, 2, 3]}'
```

### Get Flat Collections
```bash
curl http://localhost:8080/api/v1/collections/flat \
  -H "Authorization: Bearer <token>"
```

Response:
```json
[
  {
    "id": 1,
    "name": "Programming",
    "full_path": "Programming"
  },
  {
    "id": 2,
    "name": "Go",
    "full_path": "Programming > Go"
  },
  {
    "id": 3,
    "name": "Concurrency",
    "full_path": "Programming > Go > Concurrency"
  }
]
```

**Note:** The flat list includes all collections with their full hierarchical path, useful for search/selection UIs.

### Create Quiz Attempt
```bash
curl -X POST http://localhost:8080/api/v1/attempts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"quiz_id": 1}'
```

Response:
```json
{
  "id": 1,
  "quiz_id": 1,
  "status": "in_progress",
  "created_at": "2025-01-15T10:30:00Z",
  "displayed_questions": [
    {
      "question_id": 1,
      "question_text": "What is the output of console.log(typeof null)?",
      "options": ["undefined", "object", "null", "string"]
    },
    {
      "question_id": 2,
      "question_text": "Which method adds an element to the end of an array?",
      "options": ["push()", "pop()", "shift()", "unshift()"]
    }
  ]
}
```

**Response Fields:**
- `displayed_questions` - Array of questions with server-randomized text and options. Use these exact values for display to ensure consistency with results.
- `question_text` - The randomized question text (may be one of the `alternative_questions`)
- `options` - The randomized options: may use `option_wordings`, and wrong options may be swapped for `extra_wrong_answers`. Right answers keep their index

### Update Quiz Attempt

Use `PATCH /attempts/{id}` to complete or abandon an attempt.

**Complete with answers:**
```bash
curl -X PATCH http://localhost:8080/api/v1/attempts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed",
    "answers": [
      {
        "question_id": 1,
        "user_answers": [2]
      },
      {
        "question_id": 2,
        "user_answers": [0, 2]
      }
    ]
  }'
```

**Abandon (no answers):**
```bash
curl -X PATCH http://localhost:8080/api/v1/attempts/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

**Note:** When no answers are provided, the server marks the attempt as `abandoned` (not `completed`). The response will show `"status": "abandoned"`.

**Request Fields:**
- `status` - Must be "completed"
- `answers[].question_id` - Question ID
- `answers[].user_answers` - Array of selected option indices (single element for single choice, multiple for multiple choice)

**Note:** Duplicate `question_id` entries are ignored (only the first submission per question is counted).

**Response:** Server returns the attempt with validated results including correct answers, score, and per-question feedback.

### Get Attempt History
```bash
# Basic request (returns first 20 items)
curl http://localhost:8080/api/v1/attempts \
  -H "Authorization: Bearer <token>"

# With pagination and filters
curl "http://localhost:8080/api/v1/attempts?limit=10&offset=0&search=javascript&type=exam" \
  -H "Authorization: Bearer <token>"

# Attempts at one quiz
curl "http://localhost:8080/api/v1/attempts?quiz_id=1" \
  -H "Authorization: Bearer <token>"
```

Response:
```json
{
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "quiz_id": 1,
      "quiz_title": "JavaScript Basics",
      "quiz_type": "practice",
      "attempt_number": 1,
      "status": "completed",
      "score": 80,
      "correct_count": 8,
      "total_count": 10,
      "created_at": "2025-01-15T10:30:00Z",
      "completed_at": "2025-01-15T10:45:00Z"
    },
    {
      "id": 2,
      "user_id": 1,
      "quiz_id": 1,
      "quiz_title": "JavaScript Basics",
      "quiz_type": "exam",
      "attempt_number": 2,
      "status": "abandoned",
      "score": 0,
      "correct_count": 0,
      "total_count": 10,
      "created_at": "2025-01-15T11:00:00Z",
      "completed_at": "2025-01-15T11:05:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 5,
    "has_more": false
  }
}
```

**Attempt Status Values:**
- `in_progress` - Quiz started but not yet completed
- `completed` - Quiz finished with all answers submitted
- `abandoned` - Quiz was exited early, no answers recorded

### Get Specific Attempt
```bash
curl http://localhost:8080/api/v1/attempts/1 \
  -H "Authorization: Bearer <token>"
```

### Submit Answer (Practice Mode)

Used in practice mode for immediate feedback after answering a question.

```bash
# Single choice
curl -X POST http://localhost:8080/api/v1/answers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"question_id": 1, "user_answers": [2]}'

# Multiple choice
curl -X POST http://localhost:8080/api/v1/answers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"question_id": 1, "user_answers": [0, 2]}'
```

Response:
```json
{
  "is_correct": false,
  "correct_answers": [1]
}
```

Or for multiple choice:
```json
{
  "is_correct": false,
  "correct_answers": [0, 2, 3]
}
```

## Security: Server-Side Answer Validation

**Important:** Correct answers are never sent to the client during quizzes.

- `GET /quizzes/{id}` returns questions **without** `correct_answers` fields
- The client collects user answers only
- `PATCH /attempts/{id}` receives user answers, the **server** validates and calculates the score
- `POST /answers` is only used in practice mode for immediate feedback

This prevents submitting fake scores.

## Error Responses

The API returns structured error responses:

```json
{
  "error": "Detailed error message",
  "code": "ERROR_CODE"
}
```

### Common Error Codes

| Code | Description |
|------|-------------|
| `QUIZ_NOT_FOUND` | Quiz with given ID doesn't exist |
| `NOT_QUIZ_OWNER` | User doesn't own this quiz (403) |
| `INVALID_JSON_FORMAT` | Malformed JSON in request body |
| `FILE_REQUIRED` | No file provided for import |
| `QUESTION_TEXT_REQUIRED` | Question text is missing |
| `INVALID_CORRECT_ANSWER` | Answer index is out of range |
| `ATTEMPT_NOT_FOUND` | Attempt with given ID doesn't exist |
| `INVALID_ATTEMPT_DATA` | Invalid data in attempt request (e.g., already completed) |
| `INVALID_PAGINATION_PARAMS` | Invalid pagination parameters (e.g., invalid type filter) |
| `QUESTION_NOT_FOUND` | Question with given ID doesn't exist |
| `INVALID_QUESTION_ID` | Invalid question ID format |
| `INVALID_ANSWER_DATA` | Missing user_answer or user_answers in request |
| `INVALID_CREDENTIALS` | Login failed (wrong username or password) |
| `USERNAME_TAKEN` | Username already exists |
| `COLLECTION_NOT_FOUND` | Collection with given ID doesn't exist |
| `NOT_COLLECTION_OWNER` | User doesn't own this collection (403) |
| `COLLECTION_NAME_REQUIRED` | Collection name is missing |
| `PARENT_COLLECTION_NOT_FOUND` | Parent collection doesn't exist |
| `CIRCULAR_COLLECTION_REFERENCE` | Operation would create a circular parent chain |
| `UNAUTHORIZED` | Missing or invalid authentication token |
| `INVALID_TOKEN` | Token is invalid, expired, or has been revoked |
| `INVALID_PASSWORD` | Password is not 15-72 bytes long |
| `COMMON_PASSWORD` | Password is too common, or equal to the username or "skilloper" |
| `TOO_MANY_FAILED_LOGINS` | Too many failed password checks from this IP for this username; try again after 15 minutes (`LOGIN_MAX_FAILURES`) |
| `RATE_LIMIT_EXCEEDED` | Too many requests, try again later |
| `ADMIN_REQUIRED` | Endpoint is admin only (403) |
| `USER_NOT_FOUND` | User with given ID doesn't exist |
| `INVALID_PLAN` | `plan` is not `free` or `premium` |
| `PREMIUM_REQUIRED` | The feature needs the Premium Plan |
| `INVALID_INVITE` | The invite code is missing, wrong, used, expired or revoked |
| `REGISTRATION_CLOSED` | Signup is closed (registration mode `closed` in Server settings) |
| `INVALID_SETTING` | A Server setting is outside its range |
| `INVALID_MODEL` | The Provider refused the model, or there is no key to check it with |
| `INVITE_NOT_FOUND` | No pending Invite with that ID |
| `INVALID_RATING` | Rating is not `up` or `down`, or a reason code is unknown |
| `GENERATION_NOT_FOUND` | Generation doesn't exist or isn't yours |
| `TOO_MANY_ALTERNATIVE_QUESTIONS` / `TOO_MANY_EXTRA_WRONG_ANSWERS` / `TOO_MANY_QUESTIONS` | A limit from [quiz-schema.md](quiz-schema.md#limits) was exceeded |
| `GENERATION_*`, `STUDY_NOTES_*` | See [Generate a Quiz from Study Notes](#generate-a-quiz-from-study-notes) |

### HTTP Status Codes

- `200` - Success
- `201` - Created (user registration, session creation)
- `202` - Accepted (Generation started)
- `400` - Bad Request (validation errors)
- `401` - Unauthorized (missing/invalid token, invalid credentials)
- `403` - Forbidden (not quiz owner)
- `404` - Not Found
- `409` - Conflict (username taken, Generation already pending)
- `422` - Unprocessable Entity (file validation)
- `429` - Too Many Requests (rate limit exceeded or too many failed logins)
- `500` - Internal Server Error
- `503` - Service Unavailable (generation disabled)

## Rate Limiting

Rate limiting is always on (in Redis when `REDIS_URL` is set, otherwise in memory). Limits are counted per client IP, which is the direct connection's unless `TRUSTED_PROXIES` names the proxy in front of the server (see the [API README](../skilloper-api/README.md#client-ip-behind-a-proxy)).

### Rate Limits (Default)

| Endpoint | Limit | Key |
|----------|-------|-----|
| `POST /sessions` (login) and `POST /sessions/refresh` | 5/min | IP + username |
| `POST /users` (register) | 3/min | IP + username |
| All authenticated endpoints | 120/min | User ID |

IP-only limits (3x the above values) also apply to login/register to prevent username rotation attacks.

### Failed Logins

After `LOGIN_MAX_FAILURES` (default 5) wrong passwords for one username from one IP within 15 minutes, that IP's further password checks for that username get `TOO_MANY_FAILED_LOGINS` (429) until the window passes. Other IPs can still log in, and the account is never locked. A successful login clears the count. Changing the password, clearing history and deleting the account check the password too and share the count.

### Rate Limit Headers

All responses include rate limit information:

```
X-RateLimit-Limit: 5
X-RateLimit-Remaining: 3
X-RateLimit-Reset: 1704825600
```

### Rate Limit Exceeded Response (429)

```json
{
  "error": "Too many requests. Please try again later.",
  "code": "RATE_LIMIT_EXCEEDED"
}
```

Headers on 429 responses:
```
Retry-After: 45
```

The `Retry-After` header indicates seconds until the limit resets.