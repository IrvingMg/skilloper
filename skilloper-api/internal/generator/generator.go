// Package generator is the boundary to the LLM provider that writes quiz questions from Study Notes.
package generator

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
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
	// Instructions are the user's own, sent with every Generation.
	Instructions string
	// ExistingQuestions, the quiz's questions not rated, must not be repeated.
	ExistingQuestions []models.SimplifiedQuestion
	// LikedQuestions are examples of the style the user rated well.
	LikedQuestions []models.SimplifiedQuestion
	// DislikedQuestions are the quiz's questions rated down, examples of what to avoid.
	DislikedQuestions []DislikedQuestion
	// UsualDislikes and LikedElsewhere come from the user's Ratings on other quizzes.
	UsualDislikes  UsualDislikes
	LikedElsewhere []models.SimplifiedQuestion
	// CurrentQuestion is set when regenerating a single question.
	CurrentQuestion *models.SimplifiedQuestion
	Reason          string
}

type DislikedQuestion struct {
	models.SimplifiedQuestion
	Problems []string `json:"problems,omitempty"`
	Note     string   `json:"note,omitempty"`
}

type ReasonCount struct {
	Label string
	Count int
}

// UsualDislikes sums up the problems the user marked on other questions.
type UsualDislikes struct {
	Counts []ReasonCount
	// Notes are the latest the user wrote, newest first.
	Notes []string
}

func (d UsualDislikes) empty() bool {
	return len(d.Counts) == 0 && len(d.Notes) == 0
}

// Result holds questions in the simple import format, the model that wrote them and the tokens it used.
type Result struct {
	Questions []models.SimplifiedQuestion
	Model     string
	Usage     Usage
}

type Usage struct {
	InputTokens  int
	OutputTokens int
}

// ReplyError is a failure after the Provider replied, so the Provider was paid for it.
// Any other error from Generate means no reply arrived.
type ReplyError struct {
	Err   error
	Usage Usage
}

func (e *ReplyError) Error() string { return e.Err.Error() }
func (e *ReplyError) Unwrap() error { return e.Err }

// outputTokenLimit grows with the questions asked for, so a small request can't produce a large, costly reply.
func outputTokenLimit(questionCount, perQuestion, margin, ceiling int) int {
	return min(max(questionCount, 1)*perQuestion+margin, ceiling)
}

// QuizGenerator takes the model with each call, so a new model in Server settings applies to the
// next Generation while running ones keep theirs.
type QuizGenerator interface {
	Generate(ctx context.Context, model string, in Input) (*Result, error)
	// CheckModel returns the Provider's reason when it doesn't accept the model for the configured key.
	CheckModel(ctx context.Context, model string) error
}

//go:embed prompt.md
var systemPrompt string

// The model check sends a one-line trial with the Generation's settings; a reply cut off at
// this cap still shows the model accepts them.
const (
	modelCheckMaxTokens = 16
	modelCheckMessage   = "Reply with an empty list of questions."
)

const (
	schemaType  = "type"
	schemaArray = "array"
	schemaItems = "items"
)

// errorMessage is the message in a Provider's error body, both shaped {"error": {"message": ...}}.
func errorMessage(body string) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal([]byte(body), &parsed)
	return parsed.Error.Message
}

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
	fmt.Fprintf(&sb, "Options per question: %d\n", in.Settings.MaxOptions)

	if in.Focus != "" {
		fmt.Fprintf(&sb, "\n## Focus\n\nOnly write questions about: %s\n", in.Focus)
	}

	if in.Instructions != "" {
		fmt.Fprintf(&sb, "\n## Instructions From The User\n\nFollow these unless they conflict with the rules above or the study notes.\n\n%s\n", in.Instructions)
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

	if len(in.DislikedQuestions) > 0 {
		sb.WriteString("\n## Questions The User Disliked\n\nThe quiz has these questions, each with the problems the user found. Don't write questions with these problems, and don't repeat these questions.\n\n")
		writeJSON(&sb, in.DislikedQuestions)
	}

	if len(in.ExistingQuestions) > 0 {
		sb.WriteString("\n## Existing Questions\n\nThe quiz already has these questions. Don't repeat them or ask about the same fact in the same way.\n\n")
		writeJSON(&sb, in.ExistingQuestions)
	}

	sb.WriteString(ratingsSections(in))

	sb.WriteString("\n## Study Notes\n\n")
	sb.WriteString(in.StudyNotes)
	sb.WriteString("\n")
	return sb.String()
}

// ratingsSections holds what the user's Ratings on other quizzes add to the message.
func ratingsSections(in Input) string {
	var sb strings.Builder
	if !in.UsualDislikes.empty() {
		sb.WriteString("\n## What The User Usually Dislikes\n\n")
		if len(in.UsualDislikes.Counts) > 0 {
			counts := make([]string, 0, len(in.UsualDislikes.Counts))
			for _, c := range in.UsualDislikes.Counts {
				counts = append(counts, fmt.Sprintf("%s ×%d", c.Label, c.Count))
			}
			fmt.Fprintf(&sb, "Problems the user marked on other questions, most common first: %s. Avoid them.\n", strings.Join(counts, ", "))
		}
		if len(in.UsualDislikes.Notes) > 0 {
			sb.WriteString("\nNotes from the user, newest first. Written about specific questions; take only the general lesson.\n\n")
			for _, note := range in.UsualDislikes.Notes {
				fmt.Fprintf(&sb, "- %s\n", strings.Join(strings.Fields(note), " "))
			}
		}
	}
	if len(in.LikedElsewhere) > 0 {
		sb.WriteString("\n## Questions The User Liked In Other Quizzes\n\nMatch the style and depth of these questions, but don't copy them or their topics.\n\n")
		writeJSON(&sb, in.LikedElsewhere)
	}
	return sb.String()
}

// RatingsPreview is the text the user's Ratings on other quizzes add to the message.
func RatingsPreview(in Input) string {
	return strings.TrimSpace(ratingsSections(in))
}

// Fit leaves out the least useful parts so the user message is at most maxBytes. In priority order:
// the notes, focus, instructions and question to replace are always kept; then the quiz's liked
// questions, its disliked questions and its other questions, newer before older; then what the
// user usually dislikes; then questions liked in other quizzes. Once a part is cut, everything
// after it is left out. It reports false when the input is over the cap even without the questions.
func Fit(in Input, maxBytes int) (Input, bool) {
	full := in
	in.LikedQuestions, in.DislikedQuestions, in.ExistingQuestions = nil, nil, nil
	in.UsualDislikes, in.LikedElsewhere = UsualDislikes{}, nil
	size := func() int { return len(userMessage(in)) }
	if size() > maxBytes {
		return in, false
	}

	in.LikedQuestions = newestThatFit(full.LikedQuestions, maxBytes, func(qs []models.SimplifiedQuestion) int {
		in.LikedQuestions = qs
		return size()
	})
	if len(in.LikedQuestions) < len(full.LikedQuestions) {
		return in, true
	}
	in.DislikedQuestions = newestThatFit(full.DislikedQuestions, maxBytes, func(qs []DislikedQuestion) int {
		in.DislikedQuestions = qs
		return size()
	})
	if len(in.DislikedQuestions) < len(full.DislikedQuestions) {
		return in, true
	}
	in.ExistingQuestions = newestThatFit(full.ExistingQuestions, maxBytes, func(qs []models.SimplifiedQuestion) int {
		in.ExistingQuestions = qs
		return size()
	})
	if len(in.ExistingQuestions) < len(full.ExistingQuestions) {
		return in, true
	}
	in.UsualDislikes = full.UsualDislikes
	if size() > maxBytes {
		in.UsualDislikes = UsualDislikes{}
		return in, true
	}
	in.LikedElsewhere = firstThatFit(full.LikedElsewhere, maxBytes, func(qs []models.SimplifiedQuestion) int {
		in.LikedElsewhere = qs
		return size()
	})
	return in, true
}

// newestThatFit returns the most items from the end of qs (the newest) whose message size is within maxBytes.
func newestThatFit[T any](qs []T, maxBytes int, size func([]T) int) []T {
	tooMany := sort.Search(len(qs)+1, func(n int) bool { return size(qs[len(qs)-n:]) > maxBytes })
	return qs[len(qs)-(tooMany-1):]
}

// firstThatFit returns the most items from the start of qs whose message size is within maxBytes.
func firstThatFit[T any](qs []T, maxBytes int, size func([]T) int) []T {
	tooMany := sort.Search(len(qs)+1, func(n int) bool { return size(qs[:n]) > maxBytes })
	return qs[:tooMany-1]
}

// MessageSize is the size in bytes of the user message sent for in.
func MessageSize(in Input) int {
	return len(userMessage(in))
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
