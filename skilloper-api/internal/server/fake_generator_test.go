package server

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/irvingmg/skilloper/skilloper-api/internal/generator"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const (
	fakeModel              = "fake-model"
	fakeInputTokens        = 1200
	fakeOutputTokens       = 800
	fakeFailedInputTokens  = 900
	fakeFailedOutputTokens = 300
)

// fakeGenerator stands in for the LLM. By default it returns valid questions
// immediately; tests can queue other outcomes or make calls block.
type fakeGenerator struct {
	mu       sync.Mutex
	inputs   []generator.Input
	models   []string
	refused  map[string]string
	outcomes []fakeOutcome
	block    bool
	release  chan struct{}
	started  chan struct{}
}

type fakeOutcome struct {
	questions []models.SimplifiedQuestion
	err       error
}

var fakeUsage = generator.Usage{InputTokens: fakeInputTokens, OutputTokens: fakeOutputTokens}

func newFakeGenerator() *fakeGenerator {
	return &fakeGenerator{release: make(chan struct{}), started: make(chan struct{}, 100)}
}

func blockingGenerator() *fakeGenerator {
	g := newFakeGenerator()
	g.block = true
	return g
}

func (g *fakeGenerator) CheckModel(_ context.Context, model string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if msg, ok := g.refused[model]; ok {
		return errors.New(msg)
	}
	return nil
}

func (g *fakeGenerator) refusesModel(model, msg string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.refused == nil {
		g.refused = map[string]string{}
	}
	g.refused[model] = msg
}

func (g *fakeGenerator) Generate(ctx context.Context, model string, in generator.Input) (*generator.Result, error) {
	g.mu.Lock()
	g.inputs = append(g.inputs, in)
	g.models = append(g.models, model)
	var out *fakeOutcome
	if len(g.outcomes) > 0 {
		out = &g.outcomes[0]
		g.outcomes = g.outcomes[1:]
	}
	block := g.block
	g.mu.Unlock()
	g.started <- struct{}{}

	if block {
		select {
		case <-g.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if out != nil {
		if out.err != nil {
			return nil, out.err
		}
		return &generator.Result{Questions: out.questions, Model: fakeModel, Usage: fakeUsage}, nil
	}
	return &generator.Result{Questions: validQuestions(in.Settings.QuestionCount, "Generated"), Model: fakeModel, Usage: fakeUsage}, nil
}

func (g *fakeGenerator) returns(questions ...models.SimplifiedQuestion) *fakeGenerator {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.outcomes = append(g.outcomes, fakeOutcome{questions: questions})
	return g
}

func (g *fakeGenerator) fails(msg string) *fakeGenerator {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.outcomes = append(g.outcomes, fakeOutcome{err: errors.New(msg)})
	return g
}

// failsAfterReply fails the way a Provider does once it has replied, such as a refusal or invalid output.
func (g *fakeGenerator) failsAfterReply(msg string) *fakeGenerator {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.outcomes = append(g.outcomes, fakeOutcome{err: &generator.ReplyError{
		Err:   errors.New(msg),
		Usage: generator.Usage{InputTokens: fakeFailedInputTokens, OutputTokens: fakeFailedOutputTokens},
	}})
	return g
}

func (g *fakeGenerator) releaseAll() {
	g.mu.Lock()
	defer g.mu.Unlock()
	select {
	case <-g.release:
	default:
		close(g.release)
	}
}

func (g *fakeGenerator) lastInput() generator.Input {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.inputs[len(g.inputs)-1]
}

func (g *fakeGenerator) lastModel() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.models[len(g.models)-1]
}

func (g *fakeGenerator) calls() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.inputs)
}

func validQuestions(n int, prefix string) []models.SimplifiedQuestion {
	qs := make([]models.SimplifiedQuestion, 0, n)
	for i := range n {
		qs = append(qs, validQuestion(fmt.Sprintf("%s question %d?", prefix, i+1)))
	}
	return qs
}

func validQuestion(text string) models.SimplifiedQuestion {
	return models.SimplifiedQuestion{
		Question:     text,
		QuestionType: models.QuestionTypeSingleChoice,
		Options:      []string{"Alpha", "Beta", "Gamma"},
		Answer:       []string{"2"},
		Explanation:  "Beta is right.",
	}
}

func invalidQuestion() models.SimplifiedQuestion {
	return models.SimplifiedQuestion{
		Question: "Broken?",
		Options:  []string{"Only one"},
		Answer:   []string{"1"},
	}
}
