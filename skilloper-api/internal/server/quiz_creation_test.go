package server

import (
	"fmt"
	"net/http"
	"testing"
)

const simpleQuizJSON = `{
  "title": "Networking",
  "description": "Layers",
  "type": "exam",
  "max_options": 5,
  "questions": [
    {"question": "Transport protocol?", "options": ["HTTP", "TCP", "IP"], "answer": ["2"], "explanation": "TCP is L4"},
    {"question": "HTTP methods?", "options": ["GET", "FETCH", "POST"], "answer": ["1", "3"]}
  ]
}`

func quizCount(t *testing.T, c *client) int {
	t.Helper()
	res := c.do(http.MethodGet, "/api/v1/quizzes/summaries", nil).expect(http.StatusOK)
	return int(res.json()["pagination"].(map[string]any)["total_count"].(float64))
}

func TestDryRunImportReturnsDraftWithoutSaving(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser("alice_user", false)

	res := user.upload("/api/v1/quizzes?dry_run=true", "quiz.json", []byte(simpleQuizJSON)).expect(http.StatusOK)

	body := res.json()
	if _, hasID := body["id"]; hasID {
		t.Errorf("dry run response must not carry an id: %s", res.Body)
	}
	if body["title"] != "Networking" || body["description"] != "Layers" || body["type"] != "exam" || body["max_options"] != float64(5) {
		t.Errorf("unexpected quiz details: %s", res.Body)
	}
	questions := body["questions"].([]any)
	if len(questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(questions))
	}
	first := questions[0].(map[string]any)
	if first["question"] != "Transport protocol?" || first["explanation"] != "TCP is L4" {
		t.Errorf("unexpected first question: %v", first)
	}
	assertInts(t, first["correct_answers"], 1)
	second := questions[1].(map[string]any)
	if second["question_type"] != "multiple_choice" {
		t.Errorf("expected multiple_choice, got %v", second["question_type"])
	}
	assertInts(t, second["correct_answers"], 0, 2)

	if n := quizCount(t, user); n != 0 {
		t.Errorf("dry run saved %d quizzes", n)
	}
}

func assertInts(t *testing.T, got any, want ...int) {
	t.Helper()
	list, ok := got.([]any)
	if !ok || len(list) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i, w := range want {
		if list[i] != float64(w) {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}

func TestDryRunAcceptsInternalFormatAndJSONBody(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser("alice_user", false)

	internal := `{"format": "internal", "title": "Internal", "questions": [
		{"question": "Pick", "options": ["a", "b"], "correct_answers": [1]}]}`
	res := user.upload("/api/v1/quizzes?dry_run=true", "quiz.json", []byte(internal)).expect(http.StatusOK)
	q := res.json()["questions"].([]any)[0].(map[string]any)
	assertInts(t, q["correct_answers"], 1)

	body := map[string]any{"title": "From body", "questions": []any{
		map[string]any{"question": "Pick", "options": []string{"a", "b"}, "correct_answers": []int{0}},
	}}
	res = user.do(http.MethodPost, "/api/v1/quizzes?dry_run=true", body).expect(http.StatusOK)
	if res.json()["title"] != "From body" || res.json()["type"] != "practice" {
		t.Errorf("unexpected draft: %s", res.Body)
	}
	if n := quizCount(t, user); n != 0 {
		t.Errorf("dry run saved %d quizzes", n)
	}
}

func TestDryRunReportsValidationErrors(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser("alice_user", false)

	user.upload("/api/v1/quizzes?dry_run=true", "quiz.json", []byte(`{"title": "x", "questions": [`)).
		expectError(http.StatusBadRequest, "INVALID_JSON_FORMAT")
	user.upload("/api/v1/quizzes?dry_run=true", "quiz.json", []byte(`{"title": "x", "questions": [
		{"question": "q", "options": ["a", "b"], "answer": ["3"]}]}`)).
		expectError(http.StatusBadRequest, "INVALID_JSON_FORMAT")

	tooManyOptions := map[string]any{"title": "x", "max_options": 2, "questions": []any{
		map[string]any{"question": "q", "options": []string{"a", "b", "c"}, "correct_answers": []int{0}},
	}}
	user.do(http.MethodPost, "/api/v1/quizzes?dry_run=true", tooManyOptions).
		expectError(http.StatusBadRequest, "TOO_MANY_OPTIONS")

	outOfRange := map[string]any{"title": "x", "questions": []any{
		map[string]any{"question": "q", "options": []string{"a", "b"}, "correct_answers": []int{0, 5}, "question_type": "multiple_choice"},
	}}
	user.do(http.MethodPost, "/api/v1/quizzes?dry_run=true", outOfRange).
		expectError(http.StatusBadRequest, "INVALID_CORRECT_ANSWER")

	alternatives := make([]string, 11)
	for i := range alternatives {
		alternatives[i] = "alt"
	}
	tooManyAlternatives := map[string]any{"title": "x", "questions": []any{
		map[string]any{"question": "q", "options": []string{"a", "b"}, "correct_answers": []int{0}, "alternative_questions": alternatives},
	}}
	user.do(http.MethodPost, "/api/v1/quizzes?dry_run=true", tooManyAlternatives).
		expectError(http.StatusBadRequest, "TOO_MANY_ALTERNATIVE_QUESTIONS")
}

func TestCreateQuizInCollection(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	bob := api.createUser("bob_user", false)

	coll := alice.do(http.MethodPost, "/api/v1/collections", map[string]any{"name": "Networks"}).expect(http.StatusCreated).json()
	collID := coll["id"]

	quiz := map[string]any{"title": "Q", "collection_id": collID, "questions": []any{
		map[string]any{"question": "q", "options": []string{"a", "b"}, "correct_answers": []int{0}},
	}}
	alice.do(http.MethodPost, "/api/v1/quizzes", quiz).expect(http.StatusCreated)

	summaries := alice.do(http.MethodGet, "/api/v1/quizzes/summaries", nil).expect(http.StatusOK).json()
	first := summaries["data"].([]any)[0].(map[string]any)
	if first["collection_id"] != collID {
		t.Errorf("expected quiz in collection %v, got %v", collID, first["collection_id"])
	}

	bob.do(http.MethodPost, "/api/v1/quizzes", quiz).expectError(http.StatusForbidden, "NOT_COLLECTION_OWNER")
}

func TestQuizHoldsAtMost100Questions(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser("alice_user", false)

	questions := make([]string, 100)
	for i := range questions {
		questions[i] = fmt.Sprintf("Question %d?", i+1)
	}
	quiz := createQuiz(t, user, questions...)

	tooMany := map[string]any{"title": "Quiz", "questions": make([]any, 0, 101)}
	for i := range 101 {
		tooMany["questions"] = append(tooMany["questions"].([]any),
			map[string]any{"question": fmt.Sprintf("Q%d?", i), "options": []string{"a", "b"}, "correct_answers": []int{0}})
	}
	user.do(http.MethodPost, "/api/v1/quizzes", tooMany).expectError(http.StatusBadRequest, "TOO_MANY_QUESTIONS")
	user.do(http.MethodPut, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), tooMany).expectError(http.StatusBadRequest, "TOO_MANY_QUESTIONS")
}
