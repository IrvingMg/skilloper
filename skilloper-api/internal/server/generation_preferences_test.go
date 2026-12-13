package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const preferencesPath = "/api/v1/users/me/generation-preferences"

func TestGenerationPreferencesDefaultsAndUpdate(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	prefs := alice.do(http.MethodGet, preferencesPath, nil).expect(http.StatusOK).json()
	if prefs["instructions"] != "" || prefs["learn_from_ratings"] != true || prefs["preview"] != "" {
		t.Fatalf("unexpected defaults: %v", prefs)
	}

	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": "Prefer scenario questions.", "learn_from_ratings": false}).expect(http.StatusOK)
	prefs = alice.do(http.MethodGet, preferencesPath, nil).expect(http.StatusOK).json()
	if prefs["instructions"] != "Prefer scenario questions." || prefs["learn_from_ratings"] != false {
		t.Errorf("preferences not saved: %v", prefs)
	}

	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": strings.Repeat("é", 1000), "learn_from_ratings": true}).expect(http.StatusOK)
	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": strings.Repeat("x", 1001), "learn_from_ratings": true}).
		expectError(http.StatusBadRequest, "INSTRUCTIONS_TOO_LONG")
}

func TestGenerationPreferencesNeedGeneration(t *testing.T) {
	api := newTestAPI(t)
	plain := api.createUser("plain_user", false)
	plain.do(http.MethodGet, preferencesPath, nil).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")
	plain.do(http.MethodPut, preferencesPath, map[string]any{"instructions": "x", "learn_from_ratings": true}).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")
	plain.do(http.MethodDelete, "/api/v1/users/me/feedback-log", nil).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")

	disabled := newTestAPI(t, withoutAPIKey)
	disabled.admin().do(http.MethodGet, preferencesPath, nil).expectError(http.StatusServiceUnavailable, "GENERATION_DISABLED")
}

func preview(t *testing.T, c *client) string {
	t.Helper()
	return c.do(http.MethodGet, preferencesPath, nil).expect(http.StatusOK).json()["preview"].(string)
}

func rateDown(t *testing.T, c *client, quiz map[string]any, qid any, note string, reasons ...string) {
	t.Helper()
	c.do(http.MethodPut, ratingPath(quiz, qid), map[string]any{"rating": "down", "reasons": reasons, "note": note}).expect(http.StatusOK)
}

func saveQuiz(t *testing.T, c *client, quizID any, view map[string]any) {
	t.Helper()
	c.do(http.MethodPut, fmt.Sprintf("/api/v1/quizzes/%v", quizID), view).expect(http.StatusOK)
}

func TestFixingThumbsDownQuestionsKeepsTheirReasons(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	quiz := createQuiz(t, alice, "Edited?", "Kept?", "Unrated?", "Liked?")
	qs := editQuestions(t, alice, quiz["id"])
	rateDown(t, alice, quiz, qs[0]["id"], "trivial", "too_easy")
	rateDown(t, alice, quiz, qs[1]["id"], "", "weak_explanation")
	rateDown(t, alice, quiz, qs[2]["id"], "", "guessable")
	alice.do(http.MethodPut, ratingPath(quiz, qs[3]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)

	view := editView(t, alice, quiz["id"])
	questions := view["questions"].([]any)
	edited := questions[0].(map[string]any)
	edited["question"] = "Edited, harder?"
	delete(edited, "rating")
	delete(questions[2].(map[string]any), "rating")
	saveQuiz(t, alice, quiz["id"], view)

	got := preview(t, alice)
	for _, want := range []string{"Too easy ×1", "Weak explanation ×1", "trivial"} {
		if !strings.Contains(got, want) {
			t.Errorf("preview missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Guessable") {
		t.Errorf("removing a Rating must not be logged:\n%s", got)
	}

	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), nil).expect(http.StatusNoContent)
	got = preview(t, alice)
	if !strings.Contains(got, "Too easy ×1") || strings.Contains(got, "Weak explanation") {
		t.Errorf("the log survives deleting the quiz, its current Ratings don't:\n%s", got)
	}

	alice.do(http.MethodPost, "/api/v1/users/me/history-clearance", map[string]any{"password": testPassword}).expect(http.StatusOK)
	if !strings.Contains(preview(t, alice), "Too easy ×1") {
		t.Errorf("resetting quiz history must keep the log")
	}

	alice.do(http.MethodDelete, "/api/v1/users/me/feedback-log", nil).expect(http.StatusNoContent)
	if got := preview(t, alice); got != "" {
		t.Errorf("clearing the log should empty the preview, got:\n%s", got)
	}
}

func TestFeedbackLogKeepsTheLatestEntries(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	texts := make([]string, models.MaxQuestionsPerQuiz)
	for i := range texts {
		texts[i] = fmt.Sprintf("Q%d?", i)
	}
	quiz := createQuiz(t, alice, texts...)
	for round := range 3 {
		view := editView(t, alice, quiz["id"])
		for _, q := range view["questions"].([]any) {
			q := q.(map[string]any)
			q["rating"], q["rating_reasons"] = "down", []string{"too_hard"}
		}
		saveQuiz(t, alice, quiz["id"], view)
		for _, q := range view["questions"].([]any) {
			q := q.(map[string]any)
			q["question"] = fmt.Sprintf("%v round %d", q["question"], round)
			delete(q, "rating")
		}
		saveQuiz(t, alice, quiz["id"], view)
	}
	if got := preview(t, alice); !strings.Contains(got, "Too hard ×200") {
		t.Errorf("expected the log capped at 200 entries:\n%s", got)
	}
}

func TestDeletingAccountRemovesFeedbackLog(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	quiz := createQuiz(t, alice, "One?")
	rateDown(t, alice, quiz, editQuestions(t, alice, quiz["id"])[0]["id"], "", "duplicate")
	view := editView(t, alice, quiz["id"])
	q := view["questions"].([]any)[0].(map[string]any)
	q["question"], q["rating"] = "Changed?", nil
	saveQuiz(t, alice, quiz["id"], view)

	alice.do(http.MethodPost, "/api/v1/users/me/deletion", map[string]any{"password": testPassword}).expect(http.StatusOK)
	var left int64
	api.db.Model(&models.FeedbackLogEntry{}).Count(&left)
	if left != 0 {
		t.Errorf("deleting the account must delete its feedback log, %d entries left", left)
	}
}

func TestGenerationSendsInstructionsAndDislikedQuestions(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": "Keep explanations short.", "learn_from_ratings": false}).expect(http.StatusOK)

	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	if in := api.generator().lastInput(); in.Instructions != "Keep explanations short." {
		t.Errorf("instructions should go with a new quiz: %+v", in)
	}

	disliked := draftQuestion("Disliked?", 0, "down")
	disliked["rating_reasons"] = []string{"too_easy", "guessable"}
	disliked["rating_note"] = "obvious from the options"
	current := draftQuestion("Weak?", 0, "down")
	body := regenerateGeneration(studyNotes, current, disliked, draftQuestion("Other?", 1, ""))
	body["reason"] = "Unclear question"
	waitForGeneration(t, alice, startGeneration(t, alice, body))

	in := api.generator().lastInput()
	if in.Instructions != "Keep explanations short." || in.Reason != "Unclear question" {
		t.Errorf("instructions and reason should go with a regenerate: %+v", in)
	}
	if len(in.DislikedQuestions) != 1 {
		t.Fatalf("expected one disliked question even with learning off, got %+v", in.DislikedQuestions)
	}
	d := in.DislikedQuestions[0]
	if d.Question != "Disliked?" || fmt.Sprint(d.Problems) != "[Too easy Guessable]" || d.Note != "obvious from the options" {
		t.Errorf("disliked question should carry its reasons and note: %+v", d)
	}
}

func TestGenerationLearnsFromRatingsOnOtherQuizzes(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	collection := alice.do(http.MethodPost, "/api/v1/collections", map[string]any{"name": "Networks"}).expect(http.StatusCreated).json()

	elsewhere := createQuiz(t, alice, "Liked elsewhere?", "Easy elsewhere?")
	inCollection := alice.do(http.MethodPost, "/api/v1/quizzes", map[string]any{"title": "Net", "collection_id": collection["id"], "questions": []any{
		map[string]any{"question": "Liked in collection?", "options": []string{"a", "b"}, "correct_answers": []int{0}},
	}}).expect(http.StatusCreated).json()
	current := createQuiz(t, alice, "Liked here?", "Disliked here?")

	eq := editQuestions(t, alice, elsewhere["id"])
	alice.do(http.MethodPut, ratingPath(elsewhere, eq[0]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)
	rateDown(t, alice, elsewhere, eq[1]["id"], "way too basic", "too_easy", "weak_explanation")
	alice.do(http.MethodPut, ratingPath(inCollection, editQuestions(t, alice, inCollection["id"])[0]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)
	cq := editQuestions(t, alice, current["id"])
	alice.do(http.MethodPut, ratingPath(current, cq[0]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)
	rateDown(t, alice, current, cq[1]["id"], "here only", "too_hard")

	body := newGeneration(studyNotes, 1)
	body["collection_id"] = collection["id"]
	waitForGeneration(t, alice, startGeneration(t, alice, body))
	in := api.generator().lastInput()
	liked := make([]string, 0, len(in.LikedElsewhere))
	for _, q := range in.LikedElsewhere {
		liked = append(liked, q.Question)
	}
	if fmt.Sprint(liked) != "[Liked in collection? Liked here? Liked elsewhere?]" {
		t.Errorf("liked questions from other quizzes, same collection first then newest: %v", liked)
	}

	more := moreGeneration(studyNotes, 1)
	more["quiz_id"] = current["id"]
	waitForGeneration(t, alice, startGeneration(t, alice, more))
	in = api.generator().lastInput()
	counts := fmt.Sprint(in.UsualDislikes.Counts)
	if counts != "[{Weak explanation 1} {Too easy 1}]" || fmt.Sprint(in.UsualDislikes.Notes) != "[way too basic]" {
		t.Errorf("usual dislikes should count other quizzes only: %v %v", counts, in.UsualDislikes.Notes)
	}
	for _, q := range in.LikedElsewhere {
		if q.Question == "Liked here?" {
			t.Errorf("the current quiz is not another quiz: %+v", in.LikedElsewhere)
		}
	}

	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": "", "learn_from_ratings": false}).expect(http.StatusOK)
	waitForGeneration(t, alice, startGeneration(t, alice, more))
	if in := api.generator().lastInput(); len(in.UsualDislikes.Counts)+len(in.UsualDislikes.Notes)+len(in.LikedElsewhere) != 0 {
		t.Errorf("nothing from other quizzes when learning is off: %+v", in)
	}

	bob := api.createUser("bob_user", true)
	bob.do(http.MethodPost, "/api/v1/generations", more).expectError(http.StatusForbidden, "NOT_QUIZ_OWNER")
}

// rateOtherQuiz gives alice Ratings on another quiz: liked questions with long explanations and one disliked.
func rateOtherQuiz(t *testing.T, c *client, liked int, explanation string) {
	t.Helper()
	qs := make([]any, 0, 1+liked)
	qs = append(qs, map[string]any{"question": "Disliked elsewhere?", "options": []string{"a", "b"}, "correct_answers": []int{0}, "rating": "down", "rating_reasons": []string{"too_easy"}})
	for i := range liked {
		qs = append(qs, map[string]any{"question": fmt.Sprintf("Liked elsewhere %d?", i), "options": []string{"a", "b"}, "correct_answers": []int{0}, "explanation": explanation, "rating": "up"})
	}
	c.do(http.MethodPost, "/api/v1/quizzes", map[string]any{"title": "Other", "questions": qs}).expect(http.StatusCreated)
}

func TestGenerationInputCapDropsLearnedSectionsFirst(t *testing.T) {
	api := newTestAPI(t)
	api.useSmallestPromptCap()
	alice := api.createUser("alice_user", true)
	rateOtherQuiz(t, alice, 2, strings.Repeat("Because. ", 340))

	questions := make([]map[string]any, 0, 22)
	questions = append(questions, draftQuestion("Liked here?", 0, "up"), draftQuestion("Disliked here?", 0, "down"))
	for i := range 20 {
		q := draftQuestion(fmt.Sprintf("Existing %d?", i), 0, "")
		q["explanation"] = strings.Repeat("Because. ", 340)
		questions = append(questions, q)
	}
	waitForGeneration(t, alice, startGeneration(t, alice, moreGeneration(studyNotes, 1, questions...)))
	in := api.generator().lastInput()
	if len(in.LikedQuestions) != 1 || len(in.DislikedQuestions) != 1 {
		t.Errorf("the quiz's rated questions come before other existing ones: %+v %+v", in.LikedQuestions, in.DislikedQuestions)
	}
	if len(in.ExistingQuestions) == 0 || len(in.ExistingQuestions) == 20 {
		t.Errorf("expected some existing questions left out, got %d", len(in.ExistingQuestions))
	}
	if len(in.UsualDislikes.Counts) != 0 || len(in.LikedElsewhere) != 0 {
		t.Errorf("what comes from other quizzes goes first when the quiz's questions don't all fit: %+v %+v", in.UsualDislikes, in.LikedElsewhere)
	}
}

func TestGenerationInputCapKeepsUsualDislikesBeforeLikedElsewhere(t *testing.T) {
	api := newTestAPI(t)
	api.useSmallestPromptCap()
	alice := api.createUser("alice_user", true)
	rateOtherQuiz(t, alice, 3, strings.Repeat("Long reason. ", 2100))

	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	in := api.generator().lastInput()
	if fmt.Sprint(in.UsualDislikes.Counts) != "[{Too easy 1}]" {
		t.Errorf("usual dislikes should fit: %+v", in.UsualDislikes)
	}
	if len(in.LikedElsewhere) != 1 || in.LikedElsewhere[0].Question != "Liked elsewhere 2?" {
		t.Errorf("expected only the newest liked question from other quizzes, got %+v", in.LikedElsewhere)
	}
}

func TestGenerationRefusalCountsInstructions(t *testing.T) {
	api := newTestAPI(t)
	api.useSmallestPromptCap()
	alice := api.createUser("alice_user", true)
	current := map[string]any{"question": "Weak?", "options": []string{"x", "y"}, "correct_answers": []int{0}, "explanation": strings.Repeat("long ", 10200)}
	waitForGeneration(t, alice, startGeneration(t, alice, regenerateGeneration(studyNotes, current)))

	alice.do(http.MethodPut, preferencesPath, map[string]any{"instructions": strings.Repeat("é", 1000), "learn_from_ratings": true}).expect(http.StatusOK)
	res := alice.do(http.MethodPost, "/api/v1/generations", regenerateGeneration(studyNotes, current))
	res.expectError(http.StatusBadRequest, "GENERATION_INPUT_TOO_LARGE")
	if !strings.Contains(string(res.Body), "instructions") {
		t.Errorf("the refusal should name the instructions: %s", string(res.Body))
	}
}

func TestOnlyEditedThumbsDownQuestionsAreLogged(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	quiz := createQuiz(t, alice, "Removed?", "Still down?", "Kept?")
	qs := editQuestions(t, alice, quiz["id"])
	rateDown(t, alice, quiz, qs[0]["id"], "", "duplicate")
	rateDown(t, alice, quiz, qs[1]["id"], "", "off_topic")

	view := editView(t, alice, quiz["id"])
	questions := view["questions"].([]any)
	stillDown := questions[1].(map[string]any)
	stillDown["question"] = "Still down, edited?"
	view["questions"] = questions[1:]
	saveQuiz(t, alice, quiz["id"], view)

	if got := preview(t, alice); strings.Contains(got, "Duplicate") {
		t.Errorf("removing a thumbs-down question must not be logged:\n%s", got)
	}
	if got := preview(t, alice); !strings.Contains(got, "Off-topic ×1") {
		t.Errorf("a question edited but still rated down counts once, as a current Rating:\n%s", got)
	}
}

func TestNewestRatingsComeFirstAfterTheQuizIsSaved(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	quiz := createQuiz(t, alice, "First?", "Second?", "Third?", "Fourth?")
	qs := editQuestions(t, alice, quiz["id"])
	rateDown(t, alice, quiz, qs[1]["id"], "older note", "too_easy")
	alice.do(http.MethodPut, ratingPath(quiz, qs[3]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)
	rateDown(t, alice, quiz, qs[0]["id"], "newer note", "too_easy")
	alice.do(http.MethodPut, ratingPath(quiz, qs[2]["id"]), map[string]any{"rating": "up"}).expect(http.StatusOK)
	saveQuiz(t, alice, quiz["id"], editView(t, alice, quiz["id"]))

	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	in := api.generator().lastInput()
	if fmt.Sprint(in.UsualDislikes.Notes) != "[newer note older note]" {
		t.Errorf("notes should be newest rated first, got %v", in.UsualDislikes.Notes)
	}
	liked := make([]string, 0, len(in.LikedElsewhere))
	for _, q := range in.LikedElsewhere {
		liked = append(liked, q.Question)
	}
	if fmt.Sprint(liked) != "[Third? Fourth?]" {
		t.Errorf("liked questions should be newest rated first, got %v", liked)
	}
}
