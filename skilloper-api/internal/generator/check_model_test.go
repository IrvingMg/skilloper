package generator

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	modelFound   = `{"id": "the-model", "type": "model"}`
	notFound     = `{"type": "error", "error": {"type": "not_found_error", "message": "model: the-model"}}`
	noStructured = `{"type": "error", "error": {"type": "invalid_request_error", "message": "the-model does not support structured outputs"}}`
)

// fakeProvider answers the model lookup and the trial request separately, and keeps the trial's body.
type fakeProvider struct {
	lookupStatus int
	lookupBody   string
	trialStatus  int
	trialBody    string
	trial        map[string]any
	trialPath    string
}

func (f *fakeProvider) start(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			w.WriteHeader(f.lookupStatus)
			_, _ = w.Write([]byte(f.lookupBody))
			return
		}
		f.trialPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &f.trial)
		w.WriteHeader(f.trialStatus)
		_, _ = w.Write([]byte(f.trialBody))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

type checker func(baseURL string) error

var checkers = map[string]struct {
	check      checker
	cutOffBody string
}{
	"openai": {
		check: func(baseURL string) error {
			return NewOpenAI("k", WithBaseURL(baseURL)).CheckModel(context.Background(), "the-model")
		},
		cutOffBody: chatReplyWith(`{"questions": [`, "length"),
	},
	"anthropic": {
		check: func(baseURL string) error {
			return NewAnthropic("k", WithAnthropicBaseURL(baseURL)).CheckModel(context.Background(), "the-model")
		},
		cutOffBody: `{"id": "msg_1", "type": "message", "role": "assistant", "model": "the-model",
			"content": [{"type": "text", "text": "{\"questions\": ["}], "stop_reason": "max_tokens",
			"usage": {"input_tokens": 30, "output_tokens": 16}}`,
	},
}

func TestCheckModelAcceptsAModelThatCanRunAGeneration(t *testing.T) {
	for name, c := range checkers {
		t.Run(name, func(t *testing.T) {
			f := &fakeProvider{lookupStatus: http.StatusOK, lookupBody: modelFound, trialStatus: http.StatusOK, trialBody: c.cutOffBody}
			if err := c.check(f.start(t)); err != nil {
				t.Fatalf("a reply cut off at the cap still means the model works, got %v", err)
			}
			if f.trial["model"] != "the-model" {
				t.Errorf("the trial should use the model, got %v", f.trial["model"])
			}
			if !strings.Contains(mustJSON(t, f.trial), `"quiz_questions"`) && !strings.Contains(mustJSON(t, f.trial), `"questions"`) {
				t.Errorf("the trial should ask for the Generation's structured output: %v", f.trial)
			}
			limit := f.trial["max_completion_tokens"]
			if name == "anthropic" {
				limit = f.trial["max_tokens"]
				if !strings.Contains(mustJSON(t, f.trial["output_config"]), `"effort":"medium"`) {
					t.Errorf("the trial should use the Generation's effort: %v", f.trial["output_config"])
				}
			}
			if limit != float64(modelCheckMaxTokens) {
				t.Errorf("expected an output cap of %d, got %v", modelCheckMaxTokens, limit)
			}
		})
	}
}

func TestCheckModelReturnsTheProvidersReason(t *testing.T) {
	for name, c := range checkers {
		t.Run(name+" unknown model", func(t *testing.T) {
			f := &fakeProvider{lookupStatus: http.StatusNotFound, lookupBody: notFound, trialStatus: http.StatusOK, trialBody: c.cutOffBody}
			err := c.check(f.start(t))
			if err == nil || err.Error() != "model: the-model" {
				t.Errorf("expected the lookup's message, got %v", err)
			}
			if f.trial != nil {
				t.Errorf("an unknown model costs no trial request")
			}
		})
		t.Run(name+" model without structured output", func(t *testing.T) {
			f := &fakeProvider{lookupStatus: http.StatusOK, lookupBody: modelFound, trialStatus: http.StatusBadRequest, trialBody: noStructured}
			err := c.check(f.start(t))
			if err == nil || err.Error() != "the-model does not support structured outputs" {
				t.Errorf("expected the trial's message, got %v", err)
			}
		})
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
