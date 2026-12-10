package generator

import (
	"context"
	"errors"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const anthropicMaxTokens = 64000

// Anthropic generates questions with the Claude Messages API and structured output.
type Anthropic struct {
	client anthropic.Client
	model  string
}

type AnthropicOption func(*[]option.RequestOption)

func WithAnthropicBaseURL(url string) AnthropicOption {
	return func(opts *[]option.RequestOption) { *opts = append(*opts, option.WithBaseURL(url)) }
}

// NewAnthropic takes nothing from ANTHROPIC_* environment variables: the key passed here is the only credential.
func NewAnthropic(apiKey, model string, opts ...AnthropicOption) *Anthropic {
	reqOpts := []option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(apiKey)}
	for _, opt := range opts {
		opt(&reqOpts)
	}
	return &Anthropic{client: anthropic.NewClient(reqOpts...), model: model}
}

func (a *Anthropic) Generate(ctx context.Context, in Input) (*Result, error) {
	stream := a.client.Beta.Messages.NewStreaming(ctx, anthropic.BetaMessageNewParams{
		Model:     a.model,
		MaxTokens: anthropicMaxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(userMessage(in)))},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortMedium,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: questionsSchema()},
		},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})

	message := anthropic.BetaMessage{}
	for stream.Next() {
		if err := message.Accumulate(stream.Current()); err != nil {
			return nil, fmt.Errorf("invalid anthropic stream: %w", err)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, fmt.Errorf("anthropic request failed: %w", err)
	}

	switch message.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return nil, fmt.Errorf("anthropic refused (%s): %s", message.StopDetails.Category, message.StopDetails.Explanation)
	case anthropic.BetaStopReasonMaxTokens:
		return nil, errors.New("anthropic reply hit max_tokens")
	}

	for _, block := range message.Content {
		if text, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			questions, err := decodeQuestions(text.Text)
			if err != nil {
				return nil, err
			}
			return &Result{Questions: questions, Model: message.Model}, nil
		}
	}
	return nil, errors.New("anthropic reply had no text")
}
