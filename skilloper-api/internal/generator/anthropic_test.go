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

	if _, err := NewAnthropic("sk-ant-test", "claude-test", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), sampleInput()); err != nil {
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
		"NEVER reference \"the notes\"",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("request missing %q", want)
		}
	}
}

func TestAnthropicParsesReplyAndAnsweringModel(t *testing.T) {
	srv, _ := fakeAnthropic(t, "claude-fallback", generatedJSON, "end_turn", nil)
	result, err := NewAnthropic("k", "claude-test", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Model != "claude-fallback" {
		t.Errorf("expected the model that answered, got %q", result.Model)
	}
	if len(result.Questions) != 1 || result.Questions[0].Options[1] != "Transport" || result.Questions[0].OptionVariants[1][0] != "Layer 4" {
		t.Errorf("unexpected questions: %+v", result.Questions)
	}
}

func TestAnthropicErrors(t *testing.T) {
	input := Input{StudyNotes: "n", Settings: Settings{QuestionCount: 1, MaxOptions: 4}}

	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"bad key"}}`))
		}))
		t.Cleanup(srv.Close)
		if _, err := NewAnthropic("k", "m", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), input); err == nil {
			t.Fatal("expected an error")
		}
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
			if _, err := NewAnthropic("k", "m", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestAnthropicIgnoresEnvironmentCredentials(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "from-env")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	srv, captured := fakeAnthropic(t, "m", generatedJSON, "end_turn", nil)
	if _, err := NewAnthropic("configured", "m", WithAnthropicBaseURL(srv.URL)).Generate(context.Background(), Input{StudyNotes: "n"}); err != nil {
		t.Fatal(err)
	}
	if captured.Auth != "Bearer configured" {
		t.Errorf("expected the configured key, got %q", captured.Auth)
	}
}
