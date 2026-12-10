package generator

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	defaultOpenAIBaseURL = "https://api.openai.com/v1"
	maxErrorBodyBytes    = 2048
	maxReplyBytes        = 10 * 1024 * 1024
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
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
}

func (o *OpenAI) Generate(ctx context.Context, in Input) (*Result, error) {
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

	questions, err := decodeQuestions(msg.Content)
	if err != nil {
		return nil, err
	}
	return &Result{Questions: questions, Model: cmp.Or(chat.Model, o.model)}, nil
}
