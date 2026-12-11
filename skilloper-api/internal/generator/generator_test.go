package generator

import (
	"strings"
	"testing"
)

func TestOptionCountIsATargetWithNamedExceptions(t *testing.T) {
	user := userMessage(Input{Settings: Settings{QuestionCount: 10, MaxOptions: 5}})
	if !strings.Contains(user, "Options per question: 5") {
		t.Errorf("settings should ask for 5 options per question, got:\n%s", user)
	}
	for _, want := range []string{
		"exactly the number of options per question",
		"naturally either/or",
		"too few wrong answers",
	} {
		if !strings.Contains(systemPrompt, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}
}
