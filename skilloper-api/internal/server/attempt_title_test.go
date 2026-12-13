package server

import (
	"fmt"
	"net/http"
	"testing"
)

func historyTitles(t *testing.T, c *client) []any {
	t.Helper()
	data := c.do(http.MethodGet, "/api/v1/attempts", nil).expect(http.StatusOK).json()["data"].([]any)
	titles := make([]any, 0, len(data))
	for _, a := range data {
		titles = append(titles, a.(map[string]any)["quiz_title"])
	}
	return titles
}

func TestRenamingQuizRenamesItInHistory(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)
	quiz := createQuiz(t, alice, "One?")
	alice.do(http.MethodPost, "/api/v1/attempts", map[string]any{"quiz_id": quiz["id"]}).expect(http.StatusCreated)

	alice.do(http.MethodPut, fmt.Sprintf("/api/v1/quizzes/%v", quiz["id"]), map[string]any{
		"title":     "Renamed",
		"questions": []any{map[string]any{"question": "One?", "options": []string{"a", "b"}, "correct_answers": []int{0}}},
	}).expect(http.StatusOK)

	if titles := historyTitles(t, alice); len(titles) != 1 || titles[0] != "Renamed" {
		t.Fatalf("expected history to show the new title, got %v", titles)
	}
	res := alice.do(http.MethodGet, "/api/v1/attempts?search=renamed", nil).expect(http.StatusOK)
	if n := len(res.json()["data"].([]any)); n != 1 {
		t.Fatalf("expected search by the new title to find the attempt, got %d", n)
	}
}
