package generator

import (
	"context"
	"net/http"
	"testing"
)

func TestCheckModelReturnsTheProvidersReason(t *testing.T) {
	refusal := `{"type": "error", "error": {"type": "not_found_error", "message": "model: claude-typo"}}`
	cases := map[string]struct {
		check func(baseURL string) error
	}{
		"openai": {func(baseURL string) error {
			return NewOpenAI("k", WithBaseURL(baseURL)).CheckModel(context.Background(), "claude-typo")
		}},
		"anthropic": {func(baseURL string) error {
			return NewAnthropic("k", WithAnthropicBaseURL(baseURL)).CheckModel(context.Background(), "claude-typo")
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ok, captured := fakeOpenAI(t, http.StatusOK, `{"id": "claude-typo", "type": "model"}`)
			if err := tc.check(ok.URL); err != nil {
				t.Errorf("an accepted model has no error, got %v", err)
			}
			if captured.Path != "/models/claude-typo" && captured.Path != "/v1/models/claude-typo" {
				t.Errorf("expected the model looked up, got %s", captured.Path)
			}

			refused, _ := fakeOpenAI(t, http.StatusNotFound, refusal)
			err := tc.check(refused.URL)
			if err == nil || err.Error() != "model: claude-typo" {
				t.Errorf("expected the Provider's message, got %v", err)
			}
		})
	}
}
