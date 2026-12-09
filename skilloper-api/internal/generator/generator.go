// Package generator is the boundary to the LLM provider that writes quiz questions from Study Notes.
package generator

import (
	"context"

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

// QuizGenerator returns questions in the simple import format.
type QuizGenerator interface {
	Generate(ctx context.Context, in Input) ([]models.SimplifiedQuestion, error)
}
