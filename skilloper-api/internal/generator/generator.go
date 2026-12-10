// Package generator is the boundary to the LLM provider that writes quiz questions from Study Notes.
package generator

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

type Settings struct {
	MaxOptions    int
	QuestionCount int
}

type Input struct {
	Settings   Settings
	StudyNotes string
	Focus      string
	// ExistingQuestions must not be repeated.
	ExistingQuestions []models.SimplifiedQuestion
	// LikedQuestions are examples of the style the user rated well.
	LikedQuestions []models.SimplifiedQuestion
	// CurrentQuestion is set when regenerating a single question.
	CurrentQuestion *models.SimplifiedQuestion
	Reason          string
}

// Result holds questions in the simple import format and the model that wrote them.
type Result struct {
	Questions []models.SimplifiedQuestion
	Model     string
}

type QuizGenerator interface {
	Generate(ctx context.Context, in Input) (*Result, error)
}

//go:embed prompt.md
var systemPrompt string

const (
	schemaType  = "type"
	schemaArray = "array"
	schemaItems = "items"
)

func decodeQuestions(content string) ([]models.SimplifiedQuestion, error) {
	var out struct {
		Questions []models.SimplifiedQuestion `json:"questions"`
	}
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, fmt.Errorf("invalid structured output: %w", err)
	}
	return out.Questions, nil
}

func userMessage(in Input) string {
	var sb strings.Builder
	sb.WriteString("## Settings\n\n")
	fmt.Fprintf(&sb, "Number of questions: %d\n", in.Settings.QuestionCount)
	fmt.Fprintf(&sb, "Max options per question: %d (at least 2)\n", in.Settings.MaxOptions)

	if in.Focus != "" {
		fmt.Fprintf(&sb, "\n## Focus\n\nOnly write questions about: %s\n", in.Focus)
	}

	if in.CurrentQuestion != nil {
		sb.WriteString("\n## Question To Replace\n\nWrite one new question that replaces this one. Fix its problems and don't repeat it.\n\n")
		writeJSON(&sb, in.CurrentQuestion)
		if in.Reason != "" {
			fmt.Fprintf(&sb, "\nWhat is wrong with it: %s\n", in.Reason)
		}
	}

	if len(in.LikedQuestions) > 0 {
		sb.WriteString("\n## Questions The User Liked\n\nMatch the style and depth of these questions, but don't copy them.\n\n")
		writeJSON(&sb, in.LikedQuestions)
	}

	if len(in.ExistingQuestions) > 0 {
		sb.WriteString("\n## Existing Questions\n\nThe quiz already has these questions. Don't repeat them or ask about the same fact in the same way.\n\n")
		writeJSON(&sb, in.ExistingQuestions)
	}

	sb.WriteString("\n## Study Notes\n\n")
	sb.WriteString(in.StudyNotes)
	sb.WriteString("\n")
	return sb.String()
}

func writeJSON(sb *strings.Builder, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	sb.Write(b)
	sb.WriteString("\n")
}

func questionsSchema() map[string]any {
	str := map[string]any{schemaType: "string"}
	strList := map[string]any{schemaType: schemaArray, schemaItems: str}
	question := map[string]any{
		schemaType: "object",
		"properties": map[string]any{
			"question":              str,
			"alternative_questions": strList,
			"question_type":         map[string]any{schemaType: "string", "enum": []string{models.QuestionTypeSingleChoice, models.QuestionTypeMultipleChoice}},
			"options":               strList,
			"extra_wrong_answers":   strList,
			"option_wordings":       map[string]any{schemaType: schemaArray, schemaItems: strList},
			"answer":                strList,
			"explanation":           str,
			"code":                  str,
			"language":              str,
		},
		"additionalProperties": false,
	}
	question["required"] = []string{
		"question", "alternative_questions", "question_type", "options", "extra_wrong_answers",
		"option_wordings", "answer", "explanation", "code", "language",
	}
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"questions": map[string]any{schemaType: schemaArray, schemaItems: question}},
		"required":             []string{"questions"},
		"additionalProperties": false,
	}
}
