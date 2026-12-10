package models

import (
	"testing"
)

func TestQuestion_ApplyOptionWordings(t *testing.T) {
	tests := []struct {
		name         string
		question     Question
		options      []string
		wantModified bool // whether any option should potentially change
	}{
		{
			name: "single option with wordings",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[1]`,
				OptionWordings: `[[], ["Alt B1", "Alt B2"], []]`,
			},
			options:      []string{"Option A", "Option B", "Option C"},
			wantModified: true,
		},
		{
			name: "multiple options with wordings",
			question: Question{
				QuestionType:   QuestionTypeMultipleChoice,
				CorrectAnswers: `[0, 2]`,
				OptionWordings: `[["Alt A"], [], ["Alt C1", "Alt C2"]]`,
			},
			options:      []string{"Option A", "Option B", "Option C"},
			wantModified: true,
		},
		{
			name: "no wordings - returns unchanged",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[0]`,
				OptionWordings: "",
			},
			options:      []string{"Option A", "Option B"},
			wantModified: false,
		},
		{
			name: "empty options - returns empty",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[0]`,
				OptionWordings: `[["Alt"]]`,
			},
			options:      []string{},
			wantModified: false,
		},
		{
			name: "invalid wordings JSON - returns unchanged",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[0]`,
				OptionWordings: `invalid json`,
			},
			options:      []string{"Option A", "Option B"},
			wantModified: false,
		},
		{
			name: "empty wordings array - returns unchanged",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[0]`,
				OptionWordings: `[]`,
			},
			options:      []string{"Option A", "Option B"},
			wantModified: false,
		},
		{
			name: "all empty wording arrays - returns unchanged",
			question: Question{
				QuestionType:   QuestionTypeSingleChoice,
				CorrectAnswers: `[0]`,
				OptionWordings: `[[], []]`,
			},
			options:      []string{"Option A", "Option B"},
			wantModified: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy of options to compare
			originalOptions := make([]string, len(tt.options))
			copy(originalOptions, tt.options)

			result := tt.question.ApplyOptionWordings(tt.options)

			// Check that result is returned
			if result == nil && len(tt.options) > 0 {
				t.Error("ApplyOptionWordings returned nil for non-nil input")
			}

			// Check length is preserved
			if len(result) != len(originalOptions) {
				t.Errorf("Length changed: got %d, want %d", len(result), len(originalOptions))
			}

			if !tt.wantModified {
				// Verify options unchanged
				for i, opt := range result {
					if opt != originalOptions[i] {
						t.Errorf("Option %d was modified when it shouldn't be: got %q, want %q", i, opt, originalOptions[i])
					}
				}
			}
		})
	}
}

func TestQuestion_ApplyOptionWordings_ValidWordingSelected(t *testing.T) {
	question := Question{
		QuestionType:   QuestionTypeSingleChoice,
		CorrectAnswers: `[1]`,
		OptionWordings: `[[], ["Alt B1", "Alt B2"], []]`,
	}
	options := []string{"Option A", "Option B", "Option C"}
	validValues := map[string]bool{
		"Option B": true,
		"Alt B1":   true,
		"Alt B2":   true,
	}

	// Run multiple times to verify random selection works
	for i := 0; i < 20; i++ {
		optionsCopy := make([]string, len(options))
		copy(optionsCopy, options)

		result := question.ApplyOptionWordings(optionsCopy)

		// Check that the modified option is one of the valid values
		if !validValues[result[1]] {
			t.Errorf("Invalid value selected: got %q", result[1])
		}

		// Check that other options are unchanged
		if result[0] != "Option A" {
			t.Errorf("Option 0 should not change: got %q", result[0])
		}
		if result[2] != "Option C" {
			t.Errorf("Option 2 should not change: got %q", result[2])
		}
	}
}

func TestQuestion_ApplyOptionWordings_MultipleOptions(t *testing.T) {
	question := Question{
		QuestionType:   QuestionTypeMultipleChoice,
		CorrectAnswers: `[0, 2]`,
		OptionWordings: `[["Alt A"], [], ["Alt C"]]`,
	}
	options := []string{"Option A", "Option B", "Option C"}
	validA := map[string]bool{"Option A": true, "Alt A": true}
	validC := map[string]bool{"Option C": true, "Alt C": true}

	// Run multiple times to verify random selection works
	for i := 0; i < 20; i++ {
		optionsCopy := make([]string, len(options))
		copy(optionsCopy, options)

		result := question.ApplyOptionWordings(optionsCopy)

		// Check that options 0 and 2 have valid values
		if !validA[result[0]] {
			t.Errorf("Invalid value selected for option 0: got %q", result[0])
		}
		if !validC[result[2]] {
			t.Errorf("Invalid value selected for option 2: got %q", result[2])
		}

		// Check that option 1 is unchanged
		if result[1] != "Option B" {
			t.Errorf("Option 1 should not change: got %q", result[1])
		}
	}
}

func TestQuestion_ApplyExtraWrongAnswers_KeepsRightAnswersAndAvoidsRepeats(t *testing.T) {
	question := Question{
		Options:           `["Paris", "Rome", "Madrid", "Berlin"]`,
		CorrectAnswers:    `[2]`,
		ExtraWrongAnswers: `["Lisbon", "Vienna", "Prague"]`,
	}
	wrong := map[string]bool{"Paris": true, "Rome": true, "Berlin": true, "Lisbon": true, "Vienna": true, "Prague": true}
	seenExtra := false

	for i := 0; i < 50; i++ {
		result := question.ApplyExtraWrongAnswers([]string{"Paris", "Rome", "Madrid", "Berlin"})

		if len(result) != 4 {
			t.Fatalf("option count changed: got %d", len(result))
		}
		if result[2] != "Madrid" {
			t.Fatalf("right answer moved or changed: got %q", result[2])
		}
		seen := map[string]bool{}
		for pos, opt := range result {
			if seen[opt] {
				t.Fatalf("repeated option %q in %v", opt, result)
			}
			seen[opt] = true
			if pos != 2 && !wrong[opt] {
				t.Fatalf("unexpected wrong answer %q", opt)
			}
			if opt == "Lisbon" || opt == "Vienna" || opt == "Prague" {
				seenExtra = true
			}
		}
	}
	if !seenExtra {
		t.Error("extra wrong answers were never used")
	}
}

func TestQuestion_ApplyExtraWrongAnswers_KeepsMultipleRightAnswers(t *testing.T) {
	question := Question{
		Options:           `["A", "B", "C", "D"]`,
		CorrectAnswers:    `[0, 3]`,
		ExtraWrongAnswers: `["X", "Y"]`,
	}
	for i := 0; i < 30; i++ {
		result := question.ApplyExtraWrongAnswers([]string{"A", "B", "C", "D"})
		if result[0] != "A" || result[3] != "D" {
			t.Fatalf("right answers changed: %v", result)
		}
	}
}

func TestQuestion_ApplyExtraWrongAnswers_SkipsExtrasMatchingOptionsOrWordings(t *testing.T) {
	question := Question{
		Options:           `["TCP", "UDP"]`,
		CorrectAnswers:    `[0]`,
		OptionWordings:    `[["Transmission Control Protocol"], []]`,
		ExtraWrongAnswers: `[" tcp ", "transmission control protocol", "UDP"]`,
	}
	for i := 0; i < 20; i++ {
		result := question.ApplyExtraWrongAnswers([]string{"Transmission Control Protocol", "UDP"})
		if result[1] != "UDP" {
			t.Fatalf("an extra matching an option was used: %v", result)
		}
	}
}

func TestQuestion_ApplyExtraWrongAnswers_UnchangedWithoutExtras(t *testing.T) {
	tests := []struct {
		name     string
		question Question
	}{
		{"no extras", Question{Options: `["A", "B"]`, CorrectAnswers: `[0]`}},
		{"empty extras", Question{Options: `["A", "B"]`, CorrectAnswers: `[0]`, ExtraWrongAnswers: `[]`}},
		{"invalid extras JSON", Question{Options: `["A", "B"]`, CorrectAnswers: `[0]`, ExtraWrongAnswers: `invalid`}},
		{"invalid correct answers", Question{Options: `["A", "B"]`, CorrectAnswers: `invalid`, ExtraWrongAnswers: `["X"]`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.question.ApplyExtraWrongAnswers([]string{"A", "B"})
			if result[0] != "A" || result[1] != "B" {
				t.Errorf("options changed: %v", result)
			}
		})
	}
}
