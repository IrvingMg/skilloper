package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type capturedAnthropic struct {
	Auth string
	Beta string
	Path string
	Body map[string]any
}

// fakeAnthropic replies with a Messages stream holding one text block.
func fakeAnthropic(t *testing.T, model, text, stopReason string, stopDetails any) (*httptest.Server, *capturedAnthropic) {
	t.Helper()
	captured := &capturedAnthropic{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Auth = r.Header.Get("Authorization")
		captured.Beta = r.Header.Get("Anthropic-Beta")
		captured.Path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &captured.Body)

		w.Header().Set("Content-Type", "text/event-stream")
		events := []map[string]any{
			{"type": "message_start", "message": map[string]any{
				"id": "msg_1", "type": "message", "role": "assistant", "model": model, "content": []any{},
				"usage": map[string]any{"input_tokens": 10, "output_tokens": 0},
			}},
			{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}},
			{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": text}},
			{"type": "content_block_stop", "index": 0},
			{"type": "message_delta", "delta": map[string]any{"stop_reason": stopReason, "stop_details": stopDetails}, "usage": map[string]any{"output_tokens": 5}},
			{"type": "message_stop"},
		}
		for _, e := range events {
			b, _ := json.Marshal(e)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e["type"], b)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, captured
}

func TestAnthropicRequestCarriesModelSchemaAndContext(t *testing.T) {
	srv, captured := fakeAnthropic(t, "claude-test", generatedJSON, "end_turn", nil)

	if _, err := NewAnthropic("sk-ant-test", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "claude-test", sampleInput()); err != nil {
		t.Fatal(err)
	}

	if captured.Auth != "Bearer sk-ant-test" || captured.Path != "/v1/messages" {
		t.Errorf("unexpected auth/path: %q %q", captured.Auth, captured.Path)
	}
	if !strings.Contains(captured.Beta, "server-side-fallback") {
		t.Errorf("expected the fallback beta header, got %q", captured.Beta)
	}
	body := captured.Body
	if body["model"] != "claude-test" || body["stream"] != true || body["fallbacks"] != "default" {
		t.Errorf("unexpected model/stream/fallbacks: %v %v %v", body["model"], body["stream"], body["fallbacks"])
	}
	outputConfig := body["output_config"].(map[string]any)
	format := outputConfig["format"].(map[string]any)
	if outputConfig["effort"] != "medium" || format["type"] != "json_schema" {
		t.Errorf("unexpected output_config: %v", outputConfig)
	}
	props := format["schema"].(map[string]any)["properties"].(map[string]any)
	if _, ok := props["questions"]; !ok {
		t.Errorf("schema missing questions: %v", props)
	}

	system := body["system"].([]any)[0].(map[string]any)["text"].(string)
	user := body["messages"].([]any)[0].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	all := system + "\n" + user
	for _, want := range []string{
		"7", "5", "only chapter 3", "TCP is a transport layer protocol.",
		"Existing question about IP?", "Liked question about UDP?",
		"Current weak question?", "answer is ambiguous",
		"Prefer scenario questions.", "Disliked question about ARP?", "Too easy", "Guessable", "obvious from the options",
		"Don't write questions with these problems", "Weak explanation ×3", "explanations repeat the answer",
		"take only the general lesson", "Liked question about DNS?",
		"NEVER reference \"the notes\"",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("request missing %q", want)
		}
	}
}

func TestAnthropicParsesReplyAndAnsweringModel(t *testing.T) {
	srv, _ := fakeAnthropic(t, "claude-fallback", generatedJSON, "end_turn", nil)
	result, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "claude-test", Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Model != "claude-fallback" {
		t.Errorf("expected the model that answered, got %q", result.Model)
	}
	if len(result.Questions) != 1 || result.Questions[0].Options[1] != "Transport" || result.Questions[0].OptionWordings[1][0] != "Layer 4" {
		t.Errorf("unexpected questions: %+v", result.Questions)
	}
}

func TestAnthropicErrorsTellWhetherTheProviderReplied(t *testing.T) {
	input := Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}}

	for name, status := range map[string]int{"auth error": http.StatusUnauthorized, "server error": http.StatusInternalServerError, "overloaded": 529} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After-Ms", "1")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"nope"}}`))
			}))
			t.Cleanup(srv.Close)
			_, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", input)
			assertReplied(t, err, false, Usage{})
		})
	}

	t.Run("connection error", func(t *testing.T) {
		srv, _ := fakeAnthropic(t, "m", generatedJSON, "end_turn", nil)
		srv.Close()
		_, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", input)
		assertReplied(t, err, false, Usage{})
	})

	// streamThenStop sends message_start, then the given extra events, then drops the connection.
	streamThenStop := func(t *testing.T, extra ...map[string]any) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			events := append([]map[string]any{{"type": "message_start", "message": map[string]any{
				"id": "msg_1", "type": "message", "role": "assistant", "model": "m", "content": []any{},
				"usage": map[string]any{"input_tokens": 10, "output_tokens": 0},
			}}}, extra...)
			for _, e := range events {
				b, _ := json.Marshal(e)
				_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e["type"], b)
			}
			w.(http.Flusher).Flush()
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		}))
		t.Cleanup(srv.Close)
		return srv
	}

	t.Run("overloaded before any content", func(t *testing.T) {
		srv := streamThenStop(t, map[string]any{"type": "error", "error": map[string]any{"type": "overloaded_error", "message": "Overloaded"}})
		_, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", input)
		assertReplied(t, err, false, Usage{})
	})

	t.Run("cut off after content started", func(t *testing.T) {
		srv := streamThenStop(t,
			map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}},
			map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": `{"questions": [`}},
		)
		_, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", input)
		assertReplied(t, err, true, Usage{InputTokens: 10})
	})

	cases := map[string]struct {
		text, stopReason string
		stopDetails      any
	}{
		"refusal":           {"", "refusal", map[string]any{"type": "refusal", "category": "cyber", "explanation": "declined"}},
		"max tokens":        {`{"questions": [`, "max_tokens", nil},
		"malformed content": {"not json", "end_turn", nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv, _ := fakeAnthropic(t, "m", tc.text, tc.stopReason, tc.stopDetails)
			_, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", input)
			assertReplied(t, err, true, Usage{InputTokens: 10, OutputTokens: 5})
		})
	}
}

func TestAnthropicReportsTokenUsage(t *testing.T) {
	srv, _ := fakeAnthropic(t, "m", generatedJSON, "end_turn", nil)
	result, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Usage != (Usage{InputTokens: 10, OutputTokens: 5}) {
		t.Errorf("unexpected usage: %+v", result.Usage)
	}
}

func TestAnthropicOutputLimitScalesWithQuestionCount(t *testing.T) {
	limit := func(count int) float64 {
		srv, captured := fakeAnthropic(t, "m", generatedJSON, "end_turn", nil)
		if _, err := NewAnthropic("k", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n", Settings: Settings{QuestionCount: count}}); err != nil {
			t.Fatal(err)
		}
		return captured.Body["max_tokens"].(float64)
	}
	one, five, many := limit(1), limit(5), limit(100)
	if one < 2500 || one > 12000 || five-one != 4*2500 {
		t.Errorf("expected about 2,500 tokens per question plus a margin, got %v for 1 and %v for 5", one, five)
	}
	if many != 64000 {
		t.Errorf("output limit must be capped at 64,000, got %v", many)
	}
}

func TestAnthropicIgnoresEnvironmentCredentials(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "from-env")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	srv, captured := fakeAnthropic(t, "m", generatedJSON, "end_turn", nil)
	if _, err := NewAnthropic("configured", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), "m", Input{StudyNotes: "n"}); err != nil {
		t.Fatal(err)
	}
	if captured.Auth != "Bearer configured" {
		t.Errorf("expected the configured key, got %q", captured.Auth)
	}
}
