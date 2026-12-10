# Quiz Import Formats

This document defines the supported formats for importing quizzes into Skilloper.

Importing doesn't save directly: the app sends the file to `POST /quizzes?dry_run=true`, which converts and validates it and returns a Draft that opens in the quiz wizard. The quiz is created only when you save the wizard. Questions written by quiz generation go through the same converter and validation. See [api-endpoints.md](api-endpoints.md#dry-run-preview-an-import-or-draft).

## Supported Formats

| Format | Extension | Indexing | Best For |
|--------|-----------|----------|----------|
| **Simple JSON** | `.json` | 1-based | Users, manual creation |
| **Internal JSON** | `.json` | 0-based | API consumers, programmatic use |

---

## Simple JSON Format (Recommended for Users)

The user-friendly format with 1-based indexing and simplified `answer` field.

```json
{
  "title": "My Quiz",
  "description": "Optional description",
  "type": "practice",
  "max_options": 4,
  "questions": [
    {
      "question": "What is 2+2?",
      "options": ["1", "2", "3", "4"],
      "answer": ["4"],
      "explanation": "Basic math",
      "code": "console.log(2+2);",
      "language": "javascript",
      "alternative_questions": ["Calculate 2+2"],
      "extra_wrong_answers": ["5", "6"],
      "option_wordings": [[], [], [], ["four", "IV"]]
    }
  ]
}
```

### Simple JSON Fields

| Field | Required | Description |
|-------|----------|-------------|
| `title` | Yes | Quiz title |
| `questions` | Yes | Array of questions |
| `question` | Yes | Question text |
| `options` | Yes | Answer options (2-8) |
| `answer` | Yes | **1-based** indices as strings: `["4"]` single, `["1","2","4"]` multiple |
| `description` | No | Quiz description |
| `type` | No | `"practice"` (default) or `"exam"` |
| `max_options` | No | 2-8, limits options per question |
| `question_type` | No | `"single_choice"` or `"multiple_choice"`. If omitted, auto-detected from answer count |
| `explanation` | No | Answer explanation |
| `code` | No | Code snippet |
| `language` | No | Syntax highlighting (e.g., "javascript") |
| `alternative_questions` | No | Alternative phrasings |
| `extra_wrong_answers` | No | More wrong answers. Each attempt, wrong options are randomly swapped for these |
| `option_wordings` | No | Alternative wordings per option: `option_wordings[i]` = wordings for `options[i]` |

---

## Internal JSON Format (Advanced)

The internal API format with 0-based indexing. Used by the UI wizard and API consumers.

**Important:** Include `"format": "internal"` at the root level to use 0-based indexing. Without this field, the parser assumes Simple JSON format with 1-based indexing.

### Schema

```json
{
  "format": "internal",
  "title": "string (required)",
  "description": "string (optional)",
  "type": "practice|exam (optional, defaults to 'practice')",
  "max_options": "integer (optional, 2-8 range, defaults to 4)",
  "questions": [
    {
      "question_type": "single_choice|multiple_choice (optional, defaults to 'single_choice')",
      "question": "string (required)",
      "alternative_questions": ["string", "string"] (optional),
      "code": "string (optional)",
      "language": "string (optional)",
      "options": ["string", "string", "string"] (required),
      "extra_wrong_answers": ["string", "string"] (optional),
      "correct_answers": [0] (required, 0-based indices - single element for single_choice, multiple for multiple_choice),
      "option_wordings": [["wording1"], [], ["wording1", "wording2"]] (optional),
      "explanation": "string (optional)"
    }
  ]
}
```

## Field Reference

### Quiz Level

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | Yes | Name of the quiz |
| `description` | string | No | Brief description of the quiz content |
| `type` | string | No | Assessment mode: `"practice"` (immediate feedback) or `"exam"` (delayed feedback). Defaults to `"practice"` |
| `max_options` | integer | No | Maximum answer options per question (2-8 range). Defaults to 4. Validates that no question exceeds this limit |

### Question Level

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `question_type` | string | No | `"single_choice"` (one correct answer) or `"multiple_choice"` (multiple correct answers). Defaults to `"single_choice"` |
| `question` | string | Yes | The main question text |
| `alternative_questions` | array | No | Alternative phrasings of the question for variety on repeat attempts |
| `code` | string | No | Code snippet to display with the question |
| `language` | string | No | Programming language for syntax highlighting (e.g., "javascript", "python", "go") |
| `options` | array | Yes | Answer choices (must not exceed `max_options`) |
| `extra_wrong_answers` | array | No | More wrong answers. Each attempt, the wrong options are picked at random from the original wrong options plus these; right answers never change. Entries that match an option or wording are ignored |
| `correct_answers` | array | Yes | **Required.** Array of 0-based indices. Single element `[2]` for single_choice, multiple elements `[0, 1, 3]` for multiple_choice |
| `option_wordings` | 2D array | No | Alternative wordings per option: `option_wordings[i]` contains other wordings of `options[i]` (for example, an expanded acronym) |
| `explanation` | string | No | Explanation shown after answering, describing why the answer is correct |

## Limits

| Limit | Value | Description |
|-------|-------|-------------|
| Max file size | 10 MB | Maximum upload size for import |
| Max questions | 100 | Maximum questions per quiz |
| Max options | 8 | Maximum answer options per question |
| Min options | 2 | Minimum answer options per question |
| Max title length | 255 | Maximum characters for title |
| Max description length | 1000 | Maximum characters for description |
| Max alternative questions | 10 | Maximum alternative phrasings per question |
| Max extra wrong answers | 20 | Maximum extra wrong answers per question |

---

## Key Behaviors

- **Answer Indexing**: Simple JSON uses 1-based indices (user-friendly). Internal JSON uses 0-based indices (programmatic). The server converts automatically on import
- **Hybrid Shuffling for Variety**:
  - **Backend**: Randomly selects from `alternative_questions` and `option_wordings` for text variety, and swaps wrong options for `extra_wrong_answers` (right answers keep their position)
  - **Frontend**: Shuffles option display order while mapping selections back to original indices
  - **Result**: Each quiz attempt feels different while maintaining correct server-side validation
- **Question Order**: Questions maintain their original order
- **Validation**: API returns detailed errors if limits are exceeded or required fields are missing. All limits above are enforced, and an answer index outside the question's options is an error (it is not silently dropped). During generation, invalid questions are dropped and counted instead of failing the whole Draft
- **Duplicate Protection**: Server ignores duplicate question submissions in attempt completion

## Security Note

**Import vs API Response:**
- When **importing** a quiz, `correctAnswer`/`correct_answers` are **required** and stored securely
- When **fetching** a quiz via `GET /quizzes/{id}`, these fields are **hidden** from the response
- Answer validation happens **server-side** to prevent submitting fake scores

See [api-endpoints.md](api-endpoints.md) for details on the secure answer validation flow.

## Examples

### Single Choice Question with Code
```json
{
  "format": "internal",
  "title": "JavaScript Fundamentals",
  "description": "Test your JavaScript knowledge",
  "type": "practice",
  "max_options": 4,
  "questions": [
    {
      "question_type": "single_choice",
      "question": "What is the output of typeof null?",
      "alternative_questions": ["What does typeof null return?", "typeof null evaluates to what?"],
      "code": "console.log(typeof null);",
      "language": "javascript",
      "options": ["null", "undefined", "object", "boolean"],
      "extra_wrong_answers": ["string", "number"],
      "correct_answers": [2],
      "option_wordings": [[], [], ["object type", "the object string"], []],
      "explanation": "typeof null returns \"object\" due to a JavaScript quirk"
    }
  ]
}
```

### Multiple Choice Question
```json
{
  "question_type": "multiple_choice",
  "question": "Which are valid JavaScript data types?",
  "options": ["string", "number", "boolean", "integer"],
  "extra_wrong_answers": ["char", "float", "double"],
  "correct_answers": [0, 1, 2],
  "option_wordings": [["String"], ["Number"], ["Boolean"], []],
  "explanation": "string, number and boolean are JavaScript primitive types. JavaScript has no separate integer, char, float or double types: all numbers are of type number"
}
```

### Question with Option Limits
```json
{
  "format": "internal",
  "title": "Quick Quiz",
  "description": "Short questions with limited options",
  "type": "practice",
  "max_options": 3,
  "questions": [
    {
      "question": "Which HTTP status code indicates success?",
      "options": ["200", "404", "500"],
      "correct_answers": [0],
      "explanation": "200 OK indicates successful request"
    }
  ]
}
```