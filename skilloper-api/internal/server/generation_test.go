package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const studyNotes = "# TCP\nTCP is a transport layer protocol."

func startGeneration(t *testing.T, c *client, body map[string]any) any {
	t.Helper()
	res := c.do(http.MethodPost, "/api/v1/generations", body).expect(http.StatusAccepted).json()
	if res["status"] != "pending" {
		t.Fatalf("expected pending, got %v", res)
	}
	return res["id"]
}

func getGeneration(t *testing.T, c *client, id any) map[string]any {
	t.Helper()
	return c.do(http.MethodGet, fmt.Sprintf("/api/v1/generations/%v", id), nil).expect(http.StatusOK).json()
}

func waitForGeneration(t *testing.T, c *client, id any) map[string]any {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		g := getGeneration(t, c, id)
		if g["status"] != "pending" {
			return g
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("generation %v still pending", id)
	return nil
}

func draftQuestions(g map[string]any) []any {
	return g["draft"].(map[string]any)["questions"].([]any)
}

func TestNewGenerationLifecycle(t *testing.T) {
	api := newTestAPI(t)
	gen := blockingGenerator()
	api.restart(gen)
	alice := api.createUser("alice_user", true)

	body := newGeneration(studyNotes, 3)
	body["focus"] = "only TCP"
	body["max_options"] = 5
	id := startGeneration(t, alice, body)
	<-gen.started

	if g := getGeneration(t, alice, id); g["status"] != "pending" || g["draft"] != nil {
		t.Fatalf("expected pending without draft, got %v", g)
	}

	gen.releaseAll()
	g := waitForGeneration(t, alice, id)
	if g["status"] != "completed" || g["dropped_count"] != float64(0) || g["images_stripped"] != false {
		t.Fatalf("unexpected generation: %v", g)
	}
	questions := draftQuestions(g)
	if len(questions) != 3 {
		t.Fatalf("expected 3 questions, got %d", len(questions))
	}
	first := questions[0].(map[string]any)
	if _, hasID := first["id"]; hasID {
		t.Errorf("draft questions must not carry ids: %v", first)
	}
	assertInts(t, first["correct_answers"], 1)
	if g["draft"].(map[string]any)["max_options"] != float64(5) {
		t.Errorf("draft should carry max_options: %v", g["draft"])
	}

	in := gen.lastInput()
	if in.StudyNotes != studyNotes || in.Focus != "only TCP" || in.Settings.QuestionCount != 3 || in.Settings.MaxOptions != 5 {
		t.Errorf("unexpected generator input: %+v", in)
	}
}

func TestGenerationRecordsProviderAndModel(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.Generation.Provider = config.ProviderAnthropic })
	alice := api.createUser("alice_user", true)
	id := startGeneration(t, alice, newGeneration(studyNotes, 2))
	waitForGeneration(t, alice, id)

	var stored models.Generation
	if err := api.db.First(&stored, uint(id.(float64))).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Provider != config.ProviderAnthropic || stored.Model != fakeModel {
		t.Errorf("expected anthropic/%s, got %s/%s", fakeModel, stored.Provider, stored.Model)
	}
}

func TestGenerationDropsInvalidQuestions(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	tooManyOptions := validQuestion("Five options?")
	tooManyOptions.Options = []string{"a", "b", "c", "d", "e"}
	outOfRange := validQuestion("Out of range?")
	outOfRange.Answer = []string{"7"}
	api.generator().returns(validQuestion("Good one?"), invalidQuestion(), tooManyOptions, outOfRange, validQuestion("Good two?"))

	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 5)))
	if g["status"] != "completed" || g["dropped_count"] != float64(3) {
		t.Fatalf("expected 3 dropped, got %v", g)
	}
	questions := draftQuestions(g)
	if len(questions) != 2 || questions[1].(map[string]any)["question"] != "Good two?" {
		t.Errorf("unexpected questions: %v", questions)
	}
}

func TestGenerationFailures(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	api.generator().returns(invalidQuestion())
	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	if g["status"] != "failed" || !strings.Contains(g["error"].(string), "No valid questions") {
		t.Errorf("expected failure for no valid questions, got %v", g)
	}

	api.generator().fails("provider exploded")
	g = waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	if g["status"] != "failed" || g["error"] == "" || strings.Contains(g["error"].(string), "exploded") {
		t.Errorf("expected generic provider failure, got %v", g)
	}
}

func TestGenerationStripsImages(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	notes := "Intro ![diagram](img/osi.png) text\n<img src=\"data:image/png;base64,iVBORw0KGgo=\"> end"
	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(notes, 1)))
	if g["images_stripped"] != true {
		t.Errorf("expected images_stripped, got %v", g)
	}
	sent := api.generator().lastInput().StudyNotes
	if strings.Contains(sent, "osi.png") || strings.Contains(sent, "base64") || !strings.Contains(sent, "Intro") || !strings.Contains(sent, "end") {
		t.Errorf("images not stripped from notes: %q", sent)
	}
}

func TestGenerationIsOwnerOnly(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	bob := api.createUser("bob_user", true)

	id := startGeneration(t, alice, newGeneration(studyNotes, 1))
	bob.do(http.MethodGet, fmt.Sprintf("/api/v1/generations/%v", id), nil).expectError(http.StatusNotFound, "GENERATION_NOT_FOUND")
}

func TestGenerationRefusals(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		api := newTestAPI(t, func(c *config.Config) { c.Generation.Enabled = false })
		admin := api.admin()
		admin.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 1)).expectError(http.StatusServiceUnavailable, "GENERATION_DISABLED")
	})

	api := newTestAPI(t, func(c *config.Config) { c.Generation.MaxNotesBytes = 100 })
	gen := blockingGenerator()
	api.restart(gen)
	plain := api.createUser("plain_user", false)
	alice := api.createUser("alice_user", true)

	plain.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 1)).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration("   ", 1)).expectError(http.StatusBadRequest, "STUDY_NOTES_REQUIRED")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(strings.Repeat("x", 101), 1)).expectError(http.StatusBadRequest, "STUDY_NOTES_TOO_LARGE")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 31)).expectError(http.StatusBadRequest, "INVALID_QUESTION_COUNT")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 0)).expectError(http.StatusBadRequest, "INVALID_QUESTION_COUNT")

	// Images are stripped before measuring, so a large embedded image doesn't count.
	withImage := studyNotes + "![big](data:image/png;base64," + strings.Repeat("A", 500) + ")"
	startGeneration(t, alice, newGeneration(withImage, 1))
	<-gen.started
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 1)).expectError(http.StatusConflict, "GENERATION_ALREADY_PENDING")

	if gen.calls() != 1 {
		t.Errorf("refused requests must not reach the generator, got %d calls", gen.calls())
	}
}

func TestGenerationQuota(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.DailyQuestionQuota = 10 })
	alice := api.createUser("alice_user", true)
	admin := api.admin()

	api.generator().fails("down")
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 8)))

	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 6)))
	res := alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 5))
	res.expectError(http.StatusTooManyRequests, "GENERATION_QUOTA_EXCEEDED")
	if !strings.Contains(res.json()["error"].(string), "4 of 10") {
		t.Errorf("quota error should say what's left: %s", res.Body)
	}
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 4)))

	for range 2 {
		waitForGeneration(t, admin, startGeneration(t, admin, newGeneration(studyNotes, 10)))
	}
}

func TestGenerationQuotaEndpoint(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.DailyQuestionQuota = 10 })
	alice := api.createUser("alice_user", true)
	plain := api.createUser("plain_user", false)

	quota := alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if quota["unlimited"] != false || quota["limit"] != 10.0 || quota["used"] != 0.0 || quota["remaining"] != 10.0 {
		t.Errorf("unexpected fresh quota: %v", quota)
	}
	if _, ok := quota["next_available_at"]; ok {
		t.Errorf("nothing used, so nothing frees up: %v", quota)
	}

	api.generator().fails("down")
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 8)))
	before := time.Now()
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 6)))

	quota = alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if quota["used"] != 6.0 || quota["remaining"] != 4.0 {
		t.Errorf("failed Generations must not count: %v", quota)
	}
	next, err := time.Parse(time.RFC3339, quota["next_available_at"].(string))
	if err != nil || next.Before(before.Add(24*time.Hour-time.Minute)) || next.After(time.Now().Add(24*time.Hour+time.Minute)) {
		t.Errorf("next_available_at should be 24h after the oldest counted Generation: %v (%v)", quota["next_available_at"], err)
	}

	admin := api.admin().do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if admin["unlimited"] != true {
		t.Errorf("admins are unlimited: %v", admin)
	}
	plain.do(http.MethodGet, "/api/v1/generations/quota", nil).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")
}

func TestSavingGeneratedDraftMarksItSaved(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	bob := api.createUser("bob_user", true)

	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 2)))
	draft := g["draft"].(map[string]any)
	draft["title"] = "Generated quiz"
	draft["generation_id"] = g["id"]

	bob.do(http.MethodPost, "/api/v1/quizzes", draft).expectError(http.StatusNotFound, "GENERATION_NOT_FOUND")

	quiz := alice.do(http.MethodPost, "/api/v1/quizzes", draft).expect(http.StatusCreated).json()
	if _, has := editView(t, alice, quiz["id"])["has_study_notes"]; has {
		t.Errorf("the edit view no longer tells about Study Notes")
	}
	if getGeneration(t, alice, g["id"])["saved"] != true {
		t.Errorf("generation should be marked saved")
	}
	alice.do(http.MethodPost, "/api/v1/quizzes", draft).expectError(http.StatusBadRequest, "GENERATION_ALREADY_SAVED")
}

func TestNothingKeepsStudyNotes(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	const secret = "Confidential: the launch codes are 1234."

	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(secret, 2)))
	waitForGeneration(t, alice, startGeneration(t, alice, moreGeneration(secret, 1)))
	waitForGeneration(t, alice, startGeneration(t, alice, regenerateGeneration(secret, draftQuestion("Weak?", 0, ""))))
	draft := g["draft"].(map[string]any)
	draft["title"] = "Generated quiz"
	draft["generation_id"] = g["id"]
	alice.do(http.MethodPost, "/api/v1/quizzes", draft).expect(http.StatusCreated)

	tables, err := api.db.Migrator().GetTables()
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		rows, err := api.db.Table(table).Rows()
		if err != nil {
			t.Fatal(err)
		}
		columns, _ := rows.Columns()
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			for i, v := range values {
				if b, ok := v.([]byte); ok {
					v = string(b)
				}
				if strings.Contains(fmt.Sprint(v), "launch codes") {
					t.Errorf("%s.%s keeps the Study Notes", table, columns[i])
				}
			}
		}
		_ = rows.Close()
	}
}

func TestSavingPendingGenerationIsRefused(t *testing.T) {
	api := newTestAPI(t)
	api.restart(blockingGenerator())
	alice := api.createUser("alice_user", true)

	id := startGeneration(t, alice, newGeneration(studyNotes, 1))
	body := map[string]any{"title": "Q", "generation_id": id, "questions": []any{
		map[string]any{"question": "q", "options": []string{"a", "b"}, "correct_answers": []int{0}},
	}}
	alice.do(http.MethodPost, "/api/v1/quizzes", body).expectError(http.StatusBadRequest, "GENERATION_NOT_COMPLETED")
}

func newGeneration(notes string, count int) map[string]any {
	return map[string]any{"kind": "new", "study_notes": notes, "question_count": count, "max_options": 4}
}

func draftQuestion(text string, answer int, rating string) map[string]any {
	q := map[string]any{"question": text, "options": []string{"a", "b", "c"}, "correct_answers": []int{answer}}
	if rating != "" {
		q["rating"] = rating
	}
	return q
}

func moreGeneration(notes string, count int, questions ...map[string]any) map[string]any {
	return map[string]any{"kind": "more", "study_notes": notes, "question_count": count, "max_options": 4, "questions": questions}
}

func regenerateGeneration(notes string, current map[string]any, questions ...map[string]any) map[string]any {
	return map[string]any{"kind": "regenerate", "study_notes": notes, "max_options": 4, "question": current, "questions": questions}
}

func TestGenerateMore(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	api.generator().returns(validQuestion("Fresh one?"), validQuestion("Fresh two?"))
	body := moreGeneration(studyNotes, 2, draftQuestion("Edited one?", 1, ""), draftQuestion("Liked?", 0, "up"), draftQuestion("Disliked?", 2, "down"))
	body["focus"] = "handshakes"
	g := waitForGeneration(t, alice, startGeneration(t, alice, body))
	if g["status"] != "completed" || g["kind"] != "more" || len(draftQuestions(g)) != 2 {
		t.Fatalf("unexpected generation: %v", g)
	}

	in := api.generator().lastInput()
	if in.StudyNotes != studyNotes || in.Focus != "handshakes" || in.Settings.QuestionCount != 2 || in.Settings.MaxOptions != 4 {
		t.Errorf("unexpected input: %+v", in)
	}
	if len(in.ExistingQuestions) != 1 || in.ExistingQuestions[0].Question != "Edited one?" || in.ExistingQuestions[0].Answer[0] != "2" {
		t.Errorf("questions not rated should be sent to avoid, in simple format: %+v", in.ExistingQuestions)
	}
	if len(in.DislikedQuestions) != 1 || in.DislikedQuestions[0].Question != "Disliked?" {
		t.Errorf("disliked questions should be sent apart, only once: %+v", in.DislikedQuestions)
	}
	if len(in.LikedQuestions) != 1 || in.LikedQuestions[0].Question != "Liked?" {
		t.Errorf("liked questions should be sent as examples, only once: %+v", in.LikedQuestions)
	}

	waitForGeneration(t, alice, startGeneration(t, alice, moreGeneration(studyNotes, 1)))
	if in := api.generator().lastInput(); len(in.ExistingQuestions)+len(in.LikedQuestions) != 0 {
		t.Errorf("an empty Draft sends no questions: %+v", in)
	}
}

func TestRegenerateQuestion(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	current := map[string]any{"question": "Weak?", "options": []string{"x", "y", "z"}, "correct_answers": []int{2}}
	api.generator().returns(validQuestion("Better?"), validQuestion("Extra?"))
	body := regenerateGeneration(studyNotes, current, draftQuestion("Liked?", 0, "up"), draftQuestion("Other?", 1, ""))
	body["reason"] = "too easy"
	g := waitForGeneration(t, alice, startGeneration(t, alice, body))
	if g["kind"] != "regenerate" || len(draftQuestions(g)) != 1 || draftQuestions(g)[0].(map[string]any)["question"] != "Better?" {
		t.Fatalf("expected a single replacement, got %v", g)
	}

	in := api.generator().lastInput()
	if in.CurrentQuestion == nil || in.CurrentQuestion.Question != "Weak?" || in.CurrentQuestion.Answer[0] != "3" {
		t.Errorf("current question should be sent in simple format: %+v", in.CurrentQuestion)
	}
	if in.StudyNotes != studyNotes || in.Reason != "too easy" || in.Settings.QuestionCount != 1 {
		t.Errorf("unexpected input: %+v", in)
	}
	if len(in.LikedQuestions) != 1 || in.LikedQuestions[0].Question != "Liked?" || len(in.ExistingQuestions) != 1 || in.ExistingQuestions[0].Question != "Other?" {
		t.Errorf("the Draft's questions should be sent: %+v", in)
	}
}

func TestFollowUpsCheckStudyNotes(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.MaxNotesBytes = 100 })
	alice := api.createUser("alice_user", true)
	current := draftQuestion("Weak?", 0, "")

	for kind, body := range map[string]func(notes string) map[string]any{
		"more":       func(notes string) map[string]any { return moreGeneration(notes, 1) },
		"regenerate": func(notes string) map[string]any { return regenerateGeneration(notes, current) },
	} {
		t.Run(kind, func(t *testing.T) {
			noNotes := body("")
			delete(noNotes, "study_notes")
			alice.do(http.MethodPost, "/api/v1/generations", noNotes).expectError(http.StatusBadRequest, "STUDY_NOTES_REQUIRED")
			alice.do(http.MethodPost, "/api/v1/generations", body("  ")).expectError(http.StatusBadRequest, "STUDY_NOTES_REQUIRED")
			alice.do(http.MethodPost, "/api/v1/generations", body(strings.Repeat("x", 101))).expectError(http.StatusBadRequest, "STUDY_NOTES_TOO_LARGE")

			notes := "Intro ![diagram](data:image/png;base64," + strings.Repeat("A", 500) + ") end"
			g := waitForGeneration(t, alice, startGeneration(t, alice, body(notes)))
			sent := api.generator().lastInput().StudyNotes
			if g["images_stripped"] != true || strings.Contains(sent, "base64") || !strings.Contains(sent, "Intro") {
				t.Errorf("images should be stripped before measuring and sending: %q", sent)
			}
		})
	}
}

func TestGenerationKindIsRequired(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	body := newGeneration(studyNotes, 1)
	delete(body, "kind")
	alice.do(http.MethodPost, "/api/v1/generations", body).expectError(http.StatusBadRequest, "INVALID_GENERATION_KIND")
	body["kind"] = "other"
	alice.do(http.MethodPost, "/api/v1/generations", body).expectError(http.StatusBadRequest, "INVALID_GENERATION_KIND")
}

func TestRestartFailsPendingGenerations(t *testing.T) {
	api := newTestAPI(t)
	gen := blockingGenerator()
	api.restart(gen)
	alice := api.createUser("alice_user", true)
	id := startGeneration(t, alice, newGeneration(studyNotes, 1))
	<-gen.started
	oldServer := api.srv

	api.restart(newFakeGenerator())
	alice = api.login("alice_user")
	g := getGeneration(t, alice, id)
	if g["status"] != "failed" || !strings.Contains(g["error"].(string), "interrupted") {
		t.Fatalf("expected interrupted failure, got %v", g)
	}

	gen.releaseAll()
	oldServer.WaitForGenerations()
	if g := getGeneration(t, alice, id); g["status"] != "failed" {
		t.Errorf("a late result must not revive an interrupted generation: %v", g)
	}
	startGeneration(t, alice, newGeneration(studyNotes, 1))
}

func TestOldGenerationsAreDeleted(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	oldID := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]
	recentID := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]

	discardedID := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]
	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", discardedID), nil).expect(http.StatusNoContent)

	api.db.Exec("UPDATE generations SET created_at = ? WHERE id IN ?", time.Now().Add(-8*24*time.Hour), []any{oldID, discardedID})

	api.restart(newFakeGenerator())
	alice = api.login("alice_user")
	alice.do(http.MethodGet, fmt.Sprintf("/api/v1/generations/%v", oldID), nil).expectError(http.StatusNotFound, "GENERATION_NOT_FOUND")
	getGeneration(t, alice, recentID)

	var left int64
	api.db.Unscoped().Model(&models.Generation{}).Where("id IN ?", []any{oldID, discardedID}).Count(&left)
	if left != 0 {
		t.Errorf("old Generations, discarded ones included, must be deleted for good, %d left", left)
	}
}

func TestResumeAndDiscard(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	bob := api.createUser("bob_user", true)

	api.generator().fails("down")
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	older := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]
	latest := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]

	resumePath := "/api/v1/generations?kind=new&status=completed&saved=false"
	list := alice.do(http.MethodGet, resumePath, nil).expect(http.StatusOK).list()
	if len(list) != 2 || list[0].(map[string]any)["id"] != latest || list[1].(map[string]any)["id"] != older {
		t.Fatalf("expected latest then older, got %v", list)
	}
	if _, hasDraft := list[0].(map[string]any)["draft"]; hasDraft {
		t.Errorf("list should not carry drafts")
	}
	if len(bob.do(http.MethodGet, resumePath, nil).expect(http.StatusOK).list()) != 0 {
		t.Errorf("bob must not see alice's generations")
	}

	bob.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", latest), nil).expectError(http.StatusNotFound, "GENERATION_NOT_FOUND")
	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", latest), nil).expect(http.StatusNoContent)
	list = alice.do(http.MethodGet, resumePath, nil).expect(http.StatusOK).list()
	if len(list) != 1 || list[0].(map[string]any)["id"] != older {
		t.Errorf("expected only the older generation left, got %v", list)
	}
}

func TestDiscardingKeepsQuotaUsedAndClearsDraft(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.DailyQuestionQuota = 10 })
	alice := api.createUser("alice_user", true)

	id := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 8)))["id"]
	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", id), nil).expect(http.StatusNoContent)
	alice.do(http.MethodGet, fmt.Sprintf("/api/v1/generations/%v", id), nil).expectError(http.StatusNotFound, "GENERATION_NOT_FOUND")

	quota := alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if quota["remaining"] != 2.0 {
		t.Errorf("discarded questions must still count: %v", quota)
	}
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 3)).expectError(http.StatusTooManyRequests, "GENERATION_QUOTA_EXCEEDED")

	var gen models.Generation
	if err := api.db.Unscoped().First(&gen, id).Error; err != nil {
		t.Fatal(err)
	}
	if gen.Draft != "" {
		t.Errorf("discarding must clear the Draft")
	}
}

func TestPendingGenerationCannotBeDiscarded(t *testing.T) {
	api := newTestAPI(t)
	api.restart(blockingGenerator())
	alice := api.createUser("alice_user", true)
	id := startGeneration(t, alice, newGeneration(studyNotes, 1))
	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", id), nil).expectError(http.StatusBadRequest, "GENERATION_PENDING")
}

func TestNewGenerationDraftKeepsDetailsForResume(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	body := newGeneration(studyNotes, 1)
	body["title"] = "Networking"
	body["description"] = "Layers"
	body["type"] = "exam"
	g := waitForGeneration(t, alice, startGeneration(t, alice, body))

	draft := g["draft"].(map[string]any)
	if draft["title"] != "Networking" || draft["description"] != "Layers" || draft["type"] != "exam" {
		t.Errorf("draft should keep the Details for Resume: %v", draft)
	}
}

func TestDeletingAccountRemovesDiscardedGenerations(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	id := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))["id"]
	alice.do(http.MethodDelete, fmt.Sprintf("/api/v1/generations/%v", id), nil).expect(http.StatusNoContent)
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))

	alice.do(http.MethodPost, "/api/v1/users/me/deletion", map[string]any{"password": testPassword}).expect(http.StatusOK)

	var left int64
	api.db.Unscoped().Model(&models.Generation{}).Count(&left)
	if left != 0 {
		t.Errorf("deleting the account must delete all its Generations for good, %d left", left)
	}
}

func TestFailedGenerationsCountOnlyWhenTheProviderReplied(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.DailyQuestionQuota = 10 })
	alice := api.createUser("alice_user", true)
	used := func() float64 {
		return alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()["used"].(float64)
	}

	api.generator().fails("connection refused")
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 5)))
	if u := used(); u != 0 {
		t.Fatalf("a failure without a reply must not count, used %v", u)
	}

	api.generator().failsAfterReply("refused")
	g := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 3)))
	if g["status"] != "failed" || strings.Contains(g["error"].(string), "refused") {
		t.Fatalf("expected a generic failure, got %v", g)
	}
	if u := used(); u != 3 {
		t.Fatalf("a failure after a reply must count, used %v", u)
	}

	api.generator().returns(invalidQuestion())
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 2)))
	if u := used(); u != 5 {
		t.Fatalf("a reply with no valid questions must count, used %v", u)
	}
}

func TestGenerationStoresTokenCounts(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	completed := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 2)))["id"]
	api.generator().failsAfterReply("max tokens")
	failed := waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 2)))["id"]

	for id, want := range map[any][2]int{completed: {fakeInputTokens, fakeOutputTokens}, failed: {fakeFailedInputTokens, fakeFailedOutputTokens}} {
		var stored models.Generation
		if err := api.db.First(&stored, uint(id.(float64))).Error; err != nil {
			t.Fatal(err)
		}
		if stored.InputTokens != want[0] || stored.OutputTokens != want[1] {
			t.Errorf("generation %v: expected tokens %v, got %d/%d", id, want, stored.InputTokens, stored.OutputTokens)
		}
	}
}

func TestGenerationInputIsCappedByLeavingOutOldQuestions(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.MaxInputBytes = 3000 })
	alice := api.createUser("alice_user", true)

	questions := make([]map[string]any, 0, 20)
	for i := 1; i <= 20; i++ {
		rating := ""
		if i == 2 {
			rating = "up"
		}
		q := draftQuestion(fmt.Sprintf("Generated question %d?", i), 0, rating)
		q["explanation"] = strings.Repeat("Because. ", 20)
		questions = append(questions, q)
	}

	waitForGeneration(t, alice, startGeneration(t, alice, moreGeneration(studyNotes, 2, questions...)))
	in := api.generator().lastInput()
	if in.StudyNotes != studyNotes {
		t.Errorf("study notes must always be sent: %q", in.StudyNotes)
	}
	if len(in.LikedQuestions) != 1 || in.LikedQuestions[0].Question != "Generated question 2?" {
		t.Errorf("liked questions come before other existing ones: %+v", in.LikedQuestions)
	}
	sent := map[string]bool{}
	for _, q := range in.ExistingQuestions {
		sent[q.Question] = true
	}
	if len(sent) == 0 || len(sent) == 19 || !sent["Generated question 20?"] || sent["Generated question 1?"] {
		t.Errorf("expected the newest existing questions kept and the oldest left out, got %v", sent)
	}
}

func TestGenerationInputOverTheCapIsRefused(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.Generation.MaxInputBytes = 3000 })
	alice := api.createUser("alice_user", true)

	current := map[string]any{"question": "Weak?", "options": []string{"x", "y"}, "correct_answers": []int{0}, "explanation": strings.Repeat("long ", 700)}
	alice.do(http.MethodPost, "/api/v1/generations", regenerateGeneration(studyNotes, current)).
		expectError(http.StatusBadRequest, "GENERATION_INPUT_TOO_LARGE")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(strings.Repeat("notes ", 600), 1)).
		expectError(http.StatusBadRequest, "GENERATION_INPUT_TOO_LARGE")

	if api.generator().calls() != 0 {
		t.Errorf("refused requests must not reach the generator")
	}
	quota := alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if quota["used"] != 0.0 {
		t.Errorf("refused requests must not count: %v", quota)
	}
}

func TestFollowUpQuestionsAreCheckedAgainstQuestionLimits(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	alternatives := make([]string, models.MaxAlternativeQuestions+1)
	for i := range alternatives {
		alternatives[i] = fmt.Sprintf("Alt %d?", i)
	}
	overLimits := map[string]map[string]any{
		"TOO_MANY_ALTERNATIVE_QUESTIONS": {"question": "Weak?", "options": []string{"x", "y"}, "correct_answers": []int{0}, "alternative_questions": alternatives},
		"TOO_MANY_EXTRA_WRONG_ANSWERS":   {"question": "Weak?", "options": []string{"x", "y"}, "correct_answers": []int{0}, "extra_wrong_answers": make([]string, models.MaxExtraWrongAnswers+1)},
		"OPTION_WORDINGS_LENGTH":         {"question": "Weak?", "options": []string{"x", "y"}, "correct_answers": []int{0}, "option_wordings": [][]string{{"a"}, {"b"}, {"c"}}},
	}
	for code, q := range overLimits {
		alice.do(http.MethodPost, "/api/v1/generations", regenerateGeneration(studyNotes, q)).expectError(http.StatusBadRequest, code)
		alice.do(http.MethodPost, "/api/v1/generations", regenerateGeneration(studyNotes, draftQuestion("Weak?", 0, ""), q)).expectError(http.StatusBadRequest, code)
		alice.do(http.MethodPost, "/api/v1/generations", moreGeneration(studyNotes, 1, q)).expectError(http.StatusBadRequest, code)
	}

	alice.do(http.MethodPost, "/api/v1/generations", moreGeneration(studyNotes, 1, map[string]any{"question": "", "options": []string{"x", "y"}, "correct_answers": []int{0}})).
		expectError(http.StatusBadRequest, "INVALID_QUESTION")

	tooMany := make([]map[string]any, models.MaxQuestionsPerQuiz+1)
	for i := range tooMany {
		tooMany[i] = draftQuestion(fmt.Sprintf("Q%d?", i), 0, "")
	}
	alice.do(http.MethodPost, "/api/v1/generations", moreGeneration(studyNotes, 1, tooMany...)).expectError(http.StatusBadRequest, "TOO_MANY_QUESTIONS")

	if api.generator().calls() != 0 {
		t.Errorf("refused requests must not reach the generator")
	}
}

func TestSimultaneousGenerationRequestsAreHandledOneAfterTheOther(t *testing.T) {
	api := newTestAPI(t)
	gen := blockingGenerator()
	api.restart(gen)
	alice := api.createUser("alice_user", true)

	const requests = 4
	codes := make(chan int, requests)
	for range requests {
		go func() {
			codes <- alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 1)).Code
		}()
	}
	accepted := 0
	for range requests {
		switch code := <-codes; code {
		case http.StatusAccepted:
			accepted++
		case http.StatusConflict:
		default:
			t.Errorf("unexpected status %d", code)
		}
	}
	if accepted != 1 {
		t.Errorf("expected exactly one Generation accepted, got %d", accepted)
	}
}
