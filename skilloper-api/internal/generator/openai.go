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
	"net/url"
	"strings"
)

const (
	defaultOpenAIBaseURL = "https://api.openai.com/v1"
	maxErrorBodyBytes    = 2048
	maxReplyBytes        = 10 * 1024 * 1024

	openAITokensPerQuestion = 2500
	openAITokensMargin      = 2000
	// The output limit of the default model, gpt-4.1-mini.
	openAIMaxTokens = 32768
)

// OpenAI generates questions with the Chat Completions API and structured output.
type OpenAI struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

type OpenAIOption func(*OpenAI)

func WithBaseURL(url string) OpenAIOption {
	return func(o *OpenAI) { o.baseURL = strings.TrimRight(url, "/") }
}

func NewOpenAI(apiKey string, opts ...OpenAIOption) *OpenAI {
	o := &OpenAI{apiKey: apiKey, baseURL: defaultOpenAIBaseURL, client: &http.Client{}}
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
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// CheckModel looks the model up, then sends a tiny request with a Generation's settings, so a
// model that exists but can't run a Generation is refused too. A reply cut off at the cap passes.
func (o *OpenAI) CheckModel(ctx context.Context, model string) error {
	lookup, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+"/models/"+url.PathEscape(model), nil)
	if err != nil {
		return err
	}
	if err := o.expectOK(lookup); err != nil {
		return err
	}
	trial, err := o.chatRequest(ctx, model, modelCheckMessage, modelCheckMaxTokens)
	if err != nil {
		return err
	}
	return o.expectOK(trial)
}

// expectOK sends req and returns the Provider's reason when it isn't accepted.
func (o *OpenAI) expectOK(req *http.Request) error {
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	res, err := o.client.Do(req)
	if err != nil {
		return fmt.Errorf("openai request failed: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	detail, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBodyBytes))
	return errors.New(cmp.Or(errorMessage(string(detail)), fmt.Sprintf("status %d", res.StatusCode)))
}

// chatRequest is a Generation's request; the model check sends the same with a tiny cap.
func (o *OpenAI) chatRequest(ctx context.Context, model, message string, maxTokens int) (*http.Request, error) {
	body, err := json.Marshal(map[string]any{
		"model": model,
		"messages": []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: message},
		},
		"max_completion_tokens": maxTokens,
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
	return req, nil
}

func (o *OpenAI) Generate(ctx context.Context, model string, in Input) (*Result, error) {
	req, err := o.chatRequest(ctx, model, userMessage(in),
		outputTokenLimit(in.Settings.QuestionCount, openAITokensPerQuestion, openAITokensMargin, openAIMaxTokens))
	if err != nil {
		return nil, err
	}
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
		return nil, &ReplyError{Err: fmt.Errorf("invalid openai response: %w", err)}
	}
	usage := Usage{InputTokens: chat.Usage.PromptTokens, OutputTokens: chat.Usage.CompletionTokens}
	afterReply := func(err error) error { return &ReplyError{Err: err, Usage: usage} }
	if len(chat.Choices) == 0 {
		return nil, afterReply(errors.New("openai returned no choices"))
	}
	choice := chat.Choices[0]
	if choice.Message.Refusal != "" {
		return nil, afterReply(fmt.Errorf("openai refused: %s", choice.Message.Refusal))
	}
	if choice.FinishReason == "length" {
		return nil, afterReply(errors.New("openai reply hit the output limit"))
	}

	questions, err := decodeQuestions(choice.Message.Content)
	if err != nil {
		return nil, afterReply(err)
	}
	return &Result{Questions: questions, Model: cmp.Or(chat.Model, model), Usage: usage}, nil
}
