package generator

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

type capturedRequest struct {
	Auth string
	Path string
	Body map[string]any
}

func fakeOpenAI(t *testing.T, status int, reply string) (*httptest.Server, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Auth = r.Header.Get("Authorization")
		captured.Path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &captured.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, captured
}

func chatReply(content string) string {
	return chatReplyWith(content, "stop")
}

func chatReplyWith(content, finishReason string) string {
	b, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}, "finish_reason": finishReason}},
		"usage":   map[string]any{"prompt_tokens": 120, "completion_tokens": 45},
	})
	return string(b)
}

const generatedJSON = `{"questions": [{
	"question": "Which layer does TCP operate at?",
	"alternative_questions": ["TCP works at which OSI layer?"],
	"question_type": "single_choice",
	"options": ["Network", "Transport"],
	"extra_wrong_answers": ["Session"],
	"option_wordings": [[], ["Layer 4"]],
	"answer": ["2"],
	"explanation": "TCP is a transport protocol.",
	"code": "",
	"language": ""
}]}`

func sampleInput() Input {
	liked := models.SimplifiedQuestion{Question: "Liked question about UDP?", Options: []string{"a", "b"}, Answer: []string{"1"}}
	existing := models.SimplifiedQuestion{Question: "Existing question about IP?", Options: []string{"a", "b"}, Answer: []string{"2"}}
	current := models.SimplifiedQuestion{Question: "Current weak question?", Options: []string{"a", "b"}, Answer: []string{"1"}}
	return Input{
		Settings:          Settings{MaxOptions: 5, QuestionCount: 7},
		StudyNotes:        "TCP is a transport layer protocol.",
		Focus:             "only chapter 3",
		ExistingQuestions: []models.SimplifiedQuestion{existing, liked},
		LikedQuestions:    []models.SimplifiedQuestion{liked},
		CurrentQuestion:   &current,
		Reason:            "answer is ambiguous",
		Instructions:      "Prefer scenario questions.",
		DislikedQuestions: []DislikedQuestion{{
			SimplifiedQuestion: models.SimplifiedQuestion{Question: "Disliked question about ARP?", Options: []string{"a", "b"}, Answer: []string{"1"}},
			Problems:           []string{"Too easy", "Guessable"},
			Note:               "obvious from the options",
		}},
		UsualDislikes: UsualDislikes{
			Counts: []ReasonCount{{Label: "Weak explanation", Count: 3}},
			Notes:  []string{"explanations repeat the answer"},
		},
		LikedElsewhere: []models.SimplifiedQuestion{{Question: "Liked question about DNS?", Options: []string{"a", "b"}, Answer: []string{"2"}}},
	}
}

func allMessages(body map[string]any) string {
	var sb strings.Builder
	for _, m := range body["messages"].([]any) {
		sb.WriteString(m.(map[string]any)["content"].(string))
		sb.WriteString("\n")
	}
	return sb.String()
}

func TestOpenAIRequestCarriesModelSchemaAndContext(t *testing.T) {
	srv, captured := fakeOpenAI(t, http.StatusOK, chatReply(generatedJSON))
	g := NewOpenAI("sk-test", WithBaseURL(srv.URL))

	if _, err := g.Generate(context.Background(), "gpt-test", sampleInput()); err != nil {
		t.Fatal(err)
	}

	if captured.Auth != "Bearer sk-test" || captured.Path != "/chat/completions" {
		t.Errorf("unexpected auth/path: %q %q", captured.Auth, captured.Path)
	}
	if captured.Body["model"] != "gpt-test" {
		t.Errorf("model not sent: %v", captured.Body["model"])
	}
	format := captured.Body["response_format"].(map[string]any)
	schema := format["json_schema"].(map[string]any)
	if format["type"] != "json_schema" || schema["strict"] != true {
		t.Errorf("expected strict json_schema response format: %v", format)
	}
	props := schema["schema"].(map[string]any)["properties"].(map[string]any)
	item := props["questions"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
	for _, field := range []string{"question", "options", "answer", "explanation", "alternative_questions", "option_wordings", "extra_wrong_answers"} {
		if _, ok := item[field]; !ok {
			t.Errorf("schema missing %s", field)
		}
	}

	messages := allMessages(captured.Body)
	for _, want := range []string{
		"7", "5", "only chapter 3", "TCP is a transport layer protocol.",
		"Existing question about IP?", "Liked question about UDP?",
		"Current weak question?", "answer is ambiguous",
		"Prefer scenario questions.", "Disliked question about ARP?", "Too easy", "Guessable", "obvious from the options",
		"Don't write questions with these problems", "Weak explanation ×3", "explanations repeat the answer",
		"take only the general lesson", "Liked question about DNS?",
		"NEVER reference \"the notes\"",
	} {
		if !strings.Contains(messages, want) {
			t.Errorf("request messages missing %q", want)
		}
	}
}

func TestOpenAIParsesStructuredReply(t *testing.T) {
	srv, _ := fakeOpenAI(t, http.StatusOK, chatReply(generatedJSON))
	result, err := NewOpenAI("k", WithBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Model != "m" {
		t.Errorf("expected the configured model when the reply names none, got %q", result.Model)
	}
	questions := result.Questions
	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}
	q := questions[0]
	if q.Question != "Which layer does TCP operate at?" || q.Answer[0] != "2" || q.Options[1] != "Transport" ||
		q.ExtraWrongAnswers[0] != "Session" || q.OptionWordings[1][0] != "Layer 4" || q.AlternativeQuestions[0] == "" {
		t.Errorf("unexpected question: %+v", q)
	}
}

func TestOpenAIErrorsTellWhetherTheProviderReplied(t *testing.T) {
	cases := map[string]struct {
		status  int
		reply   string
		replied bool
	}{
		"auth error":        {http.StatusUnauthorized, `{"error": {"message": "bad key"}}`, false},
		"server error":      {http.StatusInternalServerError, `{"error": {"message": "boom"}}`, false},
		"overloaded":        {http.StatusServiceUnavailable, `{"error": {"message": "overloaded"}}`, false},
		"refusal":           {http.StatusOK, `{"choices": [{"message": {"refusal": "I can't help with that"}}], "usage": {"prompt_tokens": 120, "completion_tokens": 45}}`, true},
		"no choices":        {http.StatusOK, `{"choices": [], "usage": {"prompt_tokens": 120, "completion_tokens": 45}}`, true},
		"malformed content": {http.StatusOK, chatReply("not json"), true},
		"output limit":      {http.StatusOK, chatReplyWith(`{"questions": [`, "length"), true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv, _ := fakeOpenAI(t, tc.status, tc.reply)
			_, err := NewOpenAI("k", WithBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}})
			assertReplied(t, err, tc.replied, Usage{InputTokens: 120, OutputTokens: 45})
		})
	}

	t.Run("connection error", func(t *testing.T) {
		srv, _ := fakeOpenAI(t, http.StatusOK, chatReply(generatedJSON))
		srv.Close()
		_, err := NewOpenAI("k", WithBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n"})
		assertReplied(t, err, false, Usage{})
	})
}

func assertReplied(t *testing.T, err error, replied bool, usage Usage) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	var replyErr *ReplyError
	if errors.As(err, &replyErr) != replied {
		t.Fatalf("expected replied=%v, got %T: %v", replied, err, err)
	}
	if replied && replyErr.Usage != usage {
		t.Errorf("expected usage %+v, got %+v", usage, replyErr.Usage)
	}
}

func TestOpenAIReportsTokenUsage(t *testing.T) {
	srv, _ := fakeOpenAI(t, http.StatusOK, chatReply(generatedJSON))
	result, err := NewOpenAI("k", WithBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Usage != (Usage{InputTokens: 120, OutputTokens: 45}) {
		t.Errorf("unexpected usage: %+v", result.Usage)
	}
}

func TestOpenAIOutputLimitScalesWithQuestionCount(t *testing.T) {
	limit := func(count int) float64 {
		srv, captured := fakeOpenAI(t, http.StatusOK, chatReply(generatedJSON))
		if _, err := NewOpenAI("k", WithBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: count}}); err != nil {
			t.Fatal(err)
		}
		return captured.Body["max_completion_tokens"].(float64)
	}
	one, five, many := limit(1), limit(5), limit(100)
	if one < 2500 || one > 6000 || five-one != 4*2500 {
		t.Errorf("expected about 2,500 tokens per question plus a margin, got %v for 1 and %v for 5", one, five)
	}
	if many > 64000 {
		t.Errorf("output limit must be capped, got %v", many)
	}
}
