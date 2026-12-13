package server

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

var historyStart = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func (a *testAPI) userID(username string) uint {
	a.t.Helper()
	var user models.User
	if err := a.db.Where("username = ?", username).First(&user).Error; err != nil {
		a.t.Fatal(err)
	}
	return user.ID
}

// seedAttempt stores an Attempt with an exact score; day orders Attempts in time.
func (a *testAPI) seedAttempt(username string, quizID any, status models.AttemptStatus, score, day int) {
	a.t.Helper()
	at := historyStart.AddDate(0, 0, day)
	attempt := models.QuizAttempt{
		UserID:    a.userID(username),
		QuizID:    uint(quizID.(float64)),
		QuizTitle: "Quiz",
		QuizType:  "practice",
		Status:    status,
		Score:     score,
		CreatedAt: at,
	}
	if status != models.AttemptStatusInProgress {
		attempt.CompletedAt = &at
	}
	if err := a.db.Create(&attempt).Error; err != nil {
		a.t.Fatal(err)
	}
}

func createNamedQuiz(t *testing.T, c *client, title string) map[string]any {
	t.Helper()
	return c.do(http.MethodPost, "/api/v1/quizzes", map[string]any{"title": title, "questions": []any{
		map[string]any{"question": "One?", "options": []string{"a", "b"}, "correct_answers": []int{0}},
	}}).expect(http.StatusCreated).json()
}

func summaries(t *testing.T, c *client, query string) []map[string]any {
	t.Helper()
	res := c.do(http.MethodGet, "/api/v1/quizzes/summaries"+query, nil).expect(http.StatusOK).json()
	return items(res)
}

func items(res map[string]any) []map[string]any {
	data := res["data"].([]any)
	out := make([]map[string]any, 0, len(data))
	for _, item := range data {
		out = append(out, item.(map[string]any))
	}
	return out
}

func titles(items []map[string]any) string {
	out := make([]any, 0, len(items))
	for _, item := range items {
		out = append(out, item["title"])
	}
	return fmt.Sprint(out)
}

func TestSummariesShowRecentCompletedScores(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createNamedQuiz(t, alice, "Go")
	for day, score := range []int{10, 20, 30, 40, 50, 60} {
		api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusCompleted, score, day)
	}
	api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusAbandoned, 0, 10)
	api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusInProgress, 0, 11)

	item := summaries(t, alice, "")[0]
	if got := fmt.Sprint(item["recent_scores"]); got != "[20 30 40 50 60]" {
		t.Errorf("expected last 5 completed scores oldest first, got %s", got)
	}
	want := historyStart.AddDate(0, 0, 5)
	got, err := time.Parse(time.RFC3339, fmt.Sprint(item["last_played_at"]))
	if err != nil || !got.Equal(want) {
		t.Errorf("expected last_played_at %v, got %v", want, item["last_played_at"])
	}
}

func TestSummariesShowNotTriedQuiz(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createNamedQuiz(t, alice, "Go")
	api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusAbandoned, 0, 1)

	item := summaries(t, alice, "")[0]
	if scores, ok := item["recent_scores"].([]any); !ok || len(scores) != 0 {
		t.Errorf("expected empty recent_scores, got %v", item["recent_scores"])
	}
	if item["last_played_at"] != nil {
		t.Errorf("expected null last_played_at, got %v", item["last_played_at"])
	}
}

func TestSummariesFilterByLastScore(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	for _, score := range []int{59, 60, 79, 80} {
		quiz := createNamedQuiz(t, alice, fmt.Sprint(score))
		api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusCompleted, 100-score, 1)
		api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusCompleted, score, 2)
	}
	abandoned := createNamedQuiz(t, alice, "abandoned")
	api.seedAttempt("alice_user", abandoned["id"], models.AttemptStatusAbandoned, 0, 3)
	createNamedQuiz(t, alice, "fresh")

	cases := map[string]string{
		"":          "[fresh abandoned 80 79 60 59]",
		"low":       "[59]",
		"medium":    "[79 60]",
		"high":      "[80]",
		"not_tried": "[fresh abandoned]",
	}
	for filter, want := range cases {
		if got := titles(summaries(t, alice, "?last_score="+filter)); got != want {
			t.Errorf("last_score=%q: expected %s, got %s", filter, want, got)
		}
	}

	alice.do(http.MethodGet, "/api/v1/quizzes/summaries?last_score=great", nil).expectError(http.StatusBadRequest, "INVALID_PAGINATION_PARAMS")
}

func TestSummariesSortByHistoryWithNotTriedLast(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	older := createNamedQuiz(t, alice, "older")
	createNamedQuiz(t, alice, "untried-old")
	weak := createNamedQuiz(t, alice, "weak")
	strong := createNamedQuiz(t, alice, "strong")
	createNamedQuiz(t, alice, "untried-new")
	api.seedAttempt("alice_user", older["id"], models.AttemptStatusCompleted, 70, 1)
	api.seedAttempt("alice_user", weak["id"], models.AttemptStatusCompleted, 30, 2)
	api.seedAttempt("alice_user", strong["id"], models.AttemptStatusCompleted, 10, 3)
	api.seedAttempt("alice_user", strong["id"], models.AttemptStatusCompleted, 90, 4)
	api.seedAttempt("alice_user", older["id"], models.AttemptStatusAbandoned, 0, 5)

	if got := titles(summaries(t, alice, "?sort=played_desc")); got != "[strong weak older untried-new untried-old]" {
		t.Errorf("played_desc: got %s", got)
	}
	if got := titles(summaries(t, alice, "?sort=score_asc")); got != "[weak older strong untried-new untried-old]" {
		t.Errorf("score_asc: got %s", got)
	}
}

func TestSummariesPaginateFilteredByLastScore(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	for i := range 3 {
		quiz := createNamedQuiz(t, alice, fmt.Sprintf("low-%d", i))
		api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusCompleted, 10*i, i)
		createNamedQuiz(t, alice, fmt.Sprintf("high-%d", i))
	}

	res := alice.do(http.MethodGet, "/api/v1/quizzes/summaries?last_score=low&sort=score_asc&limit=2&offset=1", nil).expect(http.StatusOK).json()
	pagination := res["pagination"].(map[string]any)
	if pagination["total_count"] != float64(3) || pagination["has_more"] != false {
		t.Errorf("expected 3 low quizzes and no more, got %v", pagination)
	}
	if got := titles(items(res)); got != "[low-1 low-2]" {
		t.Errorf("expected second page [low-1 low-2], got %s", got)
	}
}

func TestSummariesShowOnlyOwnAttempts(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	bob := api.createUser("bob_user", false)
	quiz := createNamedQuiz(t, alice, "Go")
	api.seedAttempt("alice_user", quiz["id"], models.AttemptStatusCompleted, 90, 1)

	if got := summaries(t, bob, ""); len(got) != 0 {
		t.Errorf("bob should not see alice's quiz, got %v", got)
	}
	adminView := summaries(t, api.admin(), "")
	if len(adminView) != 1 || len(adminView[0]["recent_scores"].([]any)) != 0 {
		t.Errorf("admin sees the quiz but not alice's Attempts, got %v", adminView)
	}
}

func TestAttemptsFilterByQuiz(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	bob := api.createUser("bob_user", false)
	goQuiz := createNamedQuiz(t, alice, "Go")
	rustQuiz := createNamedQuiz(t, alice, "Rust")
	api.seedAttempt("alice_user", goQuiz["id"], models.AttemptStatusCompleted, 50, 1)
	api.seedAttempt("alice_user", goQuiz["id"], models.AttemptStatusAbandoned, 0, 2)
	api.seedAttempt("alice_user", rustQuiz["id"], models.AttemptStatusCompleted, 90, 3)

	path := fmt.Sprintf("/api/v1/attempts?quiz_id=%v", goQuiz["id"])
	res := alice.do(http.MethodGet, path, nil).expect(http.StatusOK).json()
	data := res["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("expected the 2 Attempts at Go, got %v", data)
	}
	for _, item := range data {
		if item.(map[string]any)["quiz_id"] != goQuiz["id"] {
			t.Errorf("expected only Go Attempts, got %v", item)
		}
	}
	if got := bob.do(http.MethodGet, path, nil).expect(http.StatusOK).json()["data"].([]any); len(got) != 0 {
		t.Errorf("bob should not see alice's Attempts, got %v", got)
	}
}
