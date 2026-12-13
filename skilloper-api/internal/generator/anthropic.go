package generator

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	anthropicTokensPerQuestion = 2500
	// The margin also leaves room for thinking.
	anthropicTokensMargin = 8000
	anthropicMaxTokens    = 64000
)

// Anthropic generates questions with the Claude Messages API and structured output.
type Anthropic struct {
	client anthropic.Client
}

type AnthropicOption func(*[]option.RequestOption)

func WithAnthropicBaseURL(url string) AnthropicOption {
	return func(opts *[]option.RequestOption) { *opts = append(*opts, option.WithBaseURL(url)) }
}

// NewAnthropic takes nothing from ANTHROPIC_* environment variables: the key passed here is the only credential.
func NewAnthropic(apiKey string, opts ...AnthropicOption) *Anthropic {
	reqOpts := []option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(apiKey)}
	for _, opt := range opts {
		opt(&reqOpts)
	}
	return &Anthropic{client: anthropic.NewClient(reqOpts...)}
}

// CheckModel looks the model up, which costs nothing and fails for a model the key can't use.
func (a *Anthropic) CheckModel(ctx context.Context, model string) error {
	_, err := a.client.Models.Get(ctx, model, anthropic.ModelGetParams{})
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		return errors.New(cmp.Or(errorMessage(apiErr.RawJSON()), fmt.Sprintf("status %d", apiErr.StatusCode)))
	}
	return err
}

func (a *Anthropic) Generate(ctx context.Context, model string, in Input) (*Result, error) {
	stream := a.client.Beta.Messages.NewStreaming(ctx, anthropic.BetaMessageNewParams{
		Model:     model,
		MaxTokens: int64(outputTokenLimit(in.Settings.QuestionCount, anthropicTokensPerQuestion, anthropicTokensMargin, anthropicMaxTokens)),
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
	// The reply counts as started once content arrives: an error before that, such as
	// overloaded right after message_start, is a failure without a reply.
	replied := false
	for stream.Next() {
		if stream.Current().Type != "message_start" {
			replied = true
		}
		if err := message.Accumulate(stream.Current()); err != nil {
			return nil, &ReplyError{Err: fmt.Errorf("invalid anthropic stream: %w", err), Usage: anthropicUsage(message)}
		}
	}
	afterReply := func(err error) error { return &ReplyError{Err: err, Usage: anthropicUsage(message)} }
	if err := stream.Err(); err != nil {
		err = fmt.Errorf("anthropic request failed: %w", err)
		if replied {
			return nil, afterReply(err)
		}
		return nil, err
	}

	switch message.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return nil, afterReply(fmt.Errorf("anthropic refused (%s): %s", message.StopDetails.Category, message.StopDetails.Explanation))
	case anthropic.BetaStopReasonMaxTokens:
		return nil, afterReply(errors.New("anthropic reply hit max_tokens"))
	}

	for _, block := range message.Content {
		if text, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			questions, err := decodeQuestions(text.Text)
			if err != nil {
				return nil, afterReply(err)
			}
			return &Result{Questions: questions, Model: message.Model, Usage: anthropicUsage(message)}, nil
		}
	}
	return nil, afterReply(errors.New("anthropic reply had no text"))
}

func anthropicUsage(m anthropic.BetaMessage) Usage {
	return Usage{InputTokens: int(m.Usage.InputTokens), OutputTokens: int(m.Usage.OutputTokens)}
}
