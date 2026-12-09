package generator

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

//go:embed prompt.md
var systemPrompt string

const (
	defaultOpenAIBaseURL = "https://api.openai.com/v1"
	maxErrorBodyBytes    = 2048
	maxReplyBytes        = 10 * 1024 * 1024

	schemaType  = "type"
	schemaArray = "array"
	schemaItems = "items"
)

// OpenAI generates questions with the Chat Completions API and structured output.
type OpenAI struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

type OpenAIOption func(*OpenAI)

func WithBaseURL(url string) OpenAIOption {
	return func(o *OpenAI) { o.baseURL = strings.TrimRight(url, "/") }
}

func NewOpenAI(apiKey, model string, opts ...OpenAIOption) *OpenAI {
	o := &OpenAI{apiKey: apiKey, model: model, baseURL: defaultOpenAIBaseURL, client: &http.Client{}}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
}

func (o *OpenAI) Generate(ctx context.Context, in Input) ([]models.SimplifiedQuestion, error) {
	body, err := json.Marshal(map[string]any{
		"model": o.model,
		"messages": []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage(in)},
		},
		"response_format": map[string]any{
			schemaType: "json_schema",
			"json_schema": map[string]any{
				"name":   "quiz_questions",
				"strict": true,
				"schema": questionsSchema(),
			},
		},
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	res, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai request failed: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBodyBytes))
		return nil, fmt.Errorf("openai returned %d: %s", res.StatusCode, detail)
	}

	var chat chatResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, maxReplyBytes)).Decode(&chat); err != nil {
		return nil, fmt.Errorf("invalid openai response: %w", err)
	}
	if len(chat.Choices) == 0 {
		return nil, errors.New("openai returned no choices")
	}
	msg := chat.Choices[0].Message
	if msg.Refusal != "" {
		return nil, fmt.Errorf("openai refused: %s", msg.Refusal)
	}

	var out struct {
		Questions []models.SimplifiedQuestion `json:"questions"`
	}
	if err := json.Unmarshal([]byte(msg.Content), &out); err != nil {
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
			"extra_options":         strList,
			"option_variants":       map[string]any{schemaType: schemaArray, schemaItems: strList},
			"answer":                strList,
			"explanation":           str,
			"code":                  str,
			"language":              str,
		},
		"additionalProperties": false,
	}
	question["required"] = []string{
		"question", "alternative_questions", "question_type", "options", "extra_options",
		"option_variants", "answer", "explanation", "code", "language",
	}
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"questions": map[string]any{schemaType: schemaArray, schemaItems: question}},
		"required":             []string{"questions"},
		"additionalProperties": false,
	}
}
