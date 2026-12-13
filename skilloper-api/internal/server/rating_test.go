package server

import (
	"fmt"
	"net/http"
	"testing"
)

func createQuiz(t *testing.T, c *client, questions ...string) map[string]any {
	t.Helper()
	qs := make([]any, 0, len(questions))
	for _, q := range questions {
		qs = append(qs, map[string]any{"question": q, "options": []string{"a", "b"}, "correct_answers": []int{0}})
	}
	return c.do(http.MethodPost, "/api/v1/quizzes", map[string]any{"title": "Quiz", "questions": qs}).expect(http.StatusCreated).json()
}

func editView(t *testing.T, c *client, quizID any) map[string]any {
	t.Helper()
	return c.do(http.MethodGet, fmt.Sprintf("/api/v1/quizzes/%v?view=edit", quizID), nil).expect(http.StatusOK).json()
}

func editQuestions(t *testing.T, c *client, quizID any) []map[string]any {
	t.Helper()
	questions := editView(t, c, quizID)["questions"].([]any)
	out := make([]map[string]any, 0, len(questions))
	for _, q := range questions {
		out = append(out, q.(map[string]any))
	}
	return out
}

func ratingPath(quiz map[string]any, question any) string {
	return fmt.Sprintf("/api/v1/quizzes/%v/questions/%v/rating", quiz["id"], question)
}

func TestRatingSetChangeAndClear(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createQuiz(t, alice, "One?", "Two?")
	qid := editQuestions(t, alice, quiz["id"])[0]["id"]

	res := alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "down", "reasons": []string{"too_easy", "weak_explanation"}, "note": "says nothing new"}).expect(http.StatusOK).json()
	if res["rating_note"] != "says nothing new" {
		t.Errorf("expected the note in the response, got %v", res)
	}
	q := editQuestions(t, alice, quiz["id"])[0]
	if q["rating"] != "down" || q["rating_note"] != "says nothing new" || fmt.Sprint(q["rating_reasons"]) != "[too_easy weak_explanation]" {
		t.Fatalf("expected down rating with reasons and note, got %v", q)
	}

	play := alice.do(http.MethodGet, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), nil).expect(http.StatusOK).json()
	if pq := play["questions"].([]any)[0].(map[string]any); fmt.Sprint(pq["rating_reasons"]) != "[too_easy weak_explanation]" || pq["rating_note"] != "says nothing new" {
		t.Errorf("play view should include reasons and note: %v", pq)
	}

	alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "up", "reasons": []string{"too_easy"}, "note": "ignored"}).expect(http.StatusOK)
	q = editQuestions(t, alice, quiz["id"])[0]
	if q["rating"] != "up" || q["rating_note"] != nil || len(q["rating_reasons"].([]any)) != 0 {
		t.Fatalf("expected up rating without reasons or note, got %v", q)
	}

	play = alice.do(http.MethodGet, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), nil).expect(http.StatusOK).json()
	if play["questions"].([]any)[0].(map[string]any)["rating"] != "up" {
		t.Errorf("play view should include rating: %v", play)
	}

	alice.do(http.MethodDelete, ratingPath(quiz, qid), nil).expect(http.StatusNoContent)
	if q := editQuestions(t, alice, quiz["id"])[0]; q["rating"] != nil {
		t.Fatalf("expected rating cleared, got %v", q)
	}
}

func TestRatingRefusals(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	bob := api.createUser("bob_user", false)
	quiz := createQuiz(t, alice, "One?")
	other := createQuiz(t, bob, "Other?")
	qid := editQuestions(t, alice, quiz["id"])[0]["id"]
	otherQID := editQuestions(t, bob, other["id"])[0]["id"]

	alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "meh"}).expectError(http.StatusBadRequest, "INVALID_RATING")
	alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "down", "reasons": []string{"too_easy", "boring"}}).expectError(http.StatusBadRequest, "INVALID_RATING")
	bob.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "up"}).expectError(http.StatusForbidden, "NOT_QUIZ_OWNER")
	bob.do(http.MethodDelete, ratingPath(quiz, qid), nil).expectError(http.StatusForbidden, "NOT_QUIZ_OWNER")
	alice.do(http.MethodPut, ratingPath(quiz, otherQID), map[string]any{"rating": "up"}).expectError(http.StatusNotFound, "QUESTION_NOT_FOUND")
}

func TestRatingsSurviveQuizSave(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createQuiz(t, alice, "One?", "Two?")
	qid := editQuestions(t, alice, quiz["id"])[0]["id"]
	alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "down", "reasons": []string{"unclear_question"}, "note": "unclear"}).expect(http.StatusOK)

	view := editView(t, alice, quiz["id"])
	questions := view["questions"].([]any)
	second := questions[1].(map[string]any)
	second["rating"] = "up"
	alice.do(http.MethodPut, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), view).expect(http.StatusOK)

	saved := editQuestions(t, alice, quiz["id"])
	if saved[0]["rating"] != "down" || saved[0]["rating_note"] != "unclear" || fmt.Sprint(saved[0]["rating_reasons"]) != "[unclear_question]" {
		t.Errorf("first rating lost on save: %v", saved[0])
	}
	if saved[1]["rating"] != "up" {
		t.Errorf("second rating not applied: %v", saved[1])
	}
}

func TestExamResultsIncludeRatings(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createQuiz(t, alice, "One?")
	qid := editQuestions(t, alice, quiz["id"])[0]["id"]
	alice.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "down", "reasons": []string{"guessable"}, "note": "unclear"}).expect(http.StatusOK)

	attempt := alice.do(http.MethodPost, "/api/v1/attempts", map[string]any{"quiz_id": quiz["id"]}).expect(http.StatusCreated).json()
	result := alice.do(http.MethodPatch, fmt.Sprintf("/api/v1/attempts/%v", attempt["id"]), map[string]any{
		"status": "completed", "answers": []any{map[string]any{"question_id": qid, "user_answers": []int{0}}},
	}).expect(http.StatusOK).json()
	answer := result["answers"].([]any)[0].(map[string]any)
	if answer["rating"] != "down" || answer["rating_note"] != "unclear" || fmt.Sprint(answer["rating_reasons"]) != "[guessable]" {
		t.Errorf("expected rating and reason in attempt results, got %v", answer)
	}
}

func TestCreatingQuizKeepsDraftRatings(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := alice.do(http.MethodPost, "/api/v1/quizzes", map[string]any{"title": "Quiz", "questions": []any{
		map[string]any{"question": "One?", "options": []string{"a", "b"}, "correct_answers": []int{0}, "rating": "up"},
		map[string]any{"question": "Two?", "options": []string{"a", "b"}, "correct_answers": []int{0}, "rating": "down", "rating_reasons": []string{"too_hard"}, "rating_note": "too much"},
	}}).expect(http.StatusCreated).json()

	saved := editQuestions(t, alice, quiz["id"])
	if saved[0]["rating"] != "up" {
		t.Errorf("thumbs up lost on create: %v", saved[0])
	}
	if saved[1]["rating"] != "down" || saved[1]["rating_note"] != "too much" || fmt.Sprint(saved[1]["rating_reasons"]) != "[too_hard]" {
		t.Errorf("thumbs down lost on create: %v", saved[1])
	}
}
