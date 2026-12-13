package models

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"time"
)

const (
	QuestionTypeSingleChoice   = "single_choice"
	QuestionTypeMultipleChoice = "multiple_choice"

	QuizTypePractice = "practice"
	QuizTypeExam     = "exam"

	RatingUp   = "up"
	RatingDown = "down"
)

// RatingReasonCodes are the quick reasons a thumbs down can carry, in display order.
var RatingReasonCodes = []string{
	"wrong_answer", "unclear_question", "weak_explanation", "too_easy",
	"too_hard", "off_topic", "guessable", "duplicate",
}

var ratingReasonLabels = map[string]string{
	"wrong_answer":     "Wrong answer",
	"unclear_question": "Unclear question",
	"weak_explanation": "Weak explanation",
	"too_easy":         "Too easy",
	"too_hard":         "Too hard",
	"off_topic":        "Off-topic",
	"guessable":        "Guessable",
	"duplicate":        "Duplicate",
}

// RatingReasonLabel returns the label of a reason code, or "" for an unknown code.
func RatingReasonLabel(code string) string {
	return ratingReasonLabels[code]
}

type Quiz struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	UserID       uint       `json:"user_id" gorm:"not null;index;constraint:OnDelete:CASCADE"`
	CollectionID *uint      `json:"collection_id,omitempty" gorm:"index;constraint:OnDelete:SET NULL"`
	Title        string     `json:"title" gorm:"not null"`
	Description  string     `json:"description"`
	Type         string     `json:"type" gorm:"not null;default:'practice'"` // "practice" or "exam"
	MaxOptions   int        `json:"max_options" gorm:"not null;default:4"`   // Maximum options per question
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Questions    []Question `json:"questions" gorm:"foreignKey:QuizID"`
}

type Question struct {
	ID                   uint       `json:"id" gorm:"primaryKey"`
	QuizID               uint       `json:"quiz_id"`
	QuestionType         string     `json:"question_type" gorm:"not null;default:'single_choice'"`
	QuestionText         string     `json:"question" gorm:"not null"`
	AlternativeQuestions string     `json:"alternative_questions"`
	Code                 string     `json:"code"`
	Language             string     `json:"language"`
	Options              string     `json:"options"`
	ExtraWrongAnswers    string     `json:"extra_wrong_answers"`
	CorrectAnswers       string     `json:"correct_answers"` // JSON []int
	OptionWordings       string     `json:"option_wordings"`
	Explanation          string     `json:"explanation"`
	Rating               *string    `json:"rating"`
	RatingReasons        string     `json:"rating_reasons"` // JSON []string of reason codes
	RatingNote           *string    `json:"rating_note"`
	RatedAt              *time.Time `json:"-"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// ApplyOptionWordings randomly replaces each option with one of its alternative wordings.
func (q *Question) ApplyOptionWordings(options []string) []string {
	if len(options) == 0 || q.OptionWordings == "" {
		return options
	}

	var wordings [][]string
	if err := json.Unmarshal([]byte(q.OptionWordings), &wordings); err != nil || len(wordings) == 0 {
		return options
	}

	for i := range options {
		if i >= len(wordings) || len(wordings[i]) == 0 {
			continue
		}
		allTexts := make([]string, 0, 1+len(wordings[i]))
		allTexts = append(allTexts, options[i])
		allTexts = append(allTexts, wordings[i]...)
		options[i] = allTexts[rand.IntN(len(allTexts))]
	}

	return options
}

// ApplyExtraWrongAnswers fills the wrong-answer positions with a random pick from the
// wrong options and the extra wrong answers. Right answers keep their position and text,
// so answers are still checked by index.
func (q *Question) ApplyExtraWrongAnswers(options []string) []string {
	if len(options) == 0 || q.ExtraWrongAnswers == "" {
		return options
	}

	var extras []string
	if err := json.Unmarshal([]byte(q.ExtraWrongAnswers), &extras); err != nil || len(extras) == 0 {
		return options
	}
	var correct []int
	if err := json.Unmarshal([]byte(q.CorrectAnswers), &correct); err != nil || len(correct) == 0 {
		return options
	}
	isCorrect := make(map[int]bool, len(correct))
	for _, i := range correct {
		isCorrect[i] = true
	}

	// An extra that matches any option or wording, in any position, is skipped:
	// it could be a right answer in disguise or show up twice.
	known := q.knownOptionTexts()
	var wrongPositions []int
	var pool []string
	for i, opt := range options {
		known[normalizeOptionText(opt)] = true
		if !isCorrect[i] {
			wrongPositions = append(wrongPositions, i)
			pool = append(pool, opt)
		}
	}
	for _, extra := range extras {
		key := normalizeOptionText(extra)
		if key == "" || known[key] {
			continue
		}
		known[key] = true
		pool = append(pool, extra)
	}

	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for k, pos := range wrongPositions {
		options[pos] = pool[k]
	}
	return options
}

func (q *Question) knownOptionTexts() map[string]bool {
	known := make(map[string]bool)
	var options []string
	if err := json.Unmarshal([]byte(q.Options), &options); err == nil {
		for _, opt := range options {
			known[normalizeOptionText(opt)] = true
		}
	}
	var wordings [][]string
	if q.OptionWordings != "" {
		if err := json.Unmarshal([]byte(q.OptionWordings), &wordings); err == nil {
			for _, list := range wordings {
				for _, w := range list {
					known[normalizeOptionText(w)] = true
				}
			}
		}
	}
	return known
}

func normalizeOptionText(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

type CreateQuizRequest struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Type        string            `json:"type"`                  // "practice" or "exam"
	MaxOptions  int               `json:"max_options,omitempty"` // Optional, defaults to 4 if 0
	Questions   []QuestionRequest `json:"questions"`
	// Create only
	CollectionID *uint `json:"collection_id,omitempty"`
	GenerationID *uint `json:"generation_id,omitempty"`
}

type QuestionRequest struct {
	QuestionType         string     `json:"question_type,omitempty"`
	Question             string     `json:"question"`
	AlternativeQuestions []string   `json:"alternative_questions,omitempty"`
	Code                 string     `json:"code,omitempty"`
	Language             string     `json:"language,omitempty"`
	Options              []string   `json:"options,omitempty"`
	ExtraWrongAnswers    []string   `json:"extra_wrong_answers,omitempty"`
	CorrectAnswers       []int      `json:"correct_answers"`
	OptionWordings       [][]string `json:"option_wordings,omitempty"`
	Explanation          string     `json:"explanation,omitempty"`
	Rating               *string    `json:"rating,omitempty"`
	RatingReasons        []string   `json:"rating_reasons,omitempty"`
	RatingNote           *string    `json:"rating_note,omitempty"`
}

type QuizSummary struct {
	ID                  uint                   `json:"id"`
	Title               string                 `json:"title"`
	Description         string                 `json:"description"`
	Type                string                 `json:"type"`
	MaxOptions          int                    `json:"max_options"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
	QuestionCount       int                    `json:"question_count"`
	CollectionID        *uint                  `json:"collection_id,omitempty"`
	CollectionName      *string                `json:"collection_name,omitempty"`
	CollectionAncestors []CollectionBreadcrumb `json:"collection_ancestors,omitempty"`
	RecentScores        []int                  `json:"recent_scores"`
	LastPlayedAt        *time.Time             `json:"last_played_at"`
}

// questionResponseBase contains shared fields for question responses (unexported, for embedding only)
type questionResponseBase struct {
	ID            uint     `json:"id,omitempty"`
	QuestionType  string   `json:"question_type"`
	Question      string   `json:"question"`
	Code          string   `json:"code,omitempty"`
	Language      string   `json:"language,omitempty"`
	Options       []string `json:"options,omitempty"`
	Explanation   string   `json:"explanation,omitempty"`
	Rating        *string  `json:"rating"`
	RatingReasons []string `json:"rating_reasons"`
	RatingNote    *string  `json:"rating_note"`
}

// QuestionResponse is the response DTO for questions (answers hidden for quiz play)
type QuestionResponse struct {
	questionResponseBase
	CorrectAnswers []int `json:"-"` // Hidden from client - server validates answers
}

// QuestionResponseWithAnswers includes correct answers (for edit mode)
type QuestionResponseWithAnswers struct {
	questionResponseBase
	CorrectAnswers       []int      `json:"correct_answers"`
	AlternativeQuestions []string   `json:"alternative_questions,omitempty"`
	ExtraWrongAnswers    []string   `json:"extra_wrong_answers,omitempty"`
	OptionWordings       [][]string `json:"option_wordings,omitempty"`
}

// quizResponseBase contains shared fields for quiz responses (unexported, for embedding only)
type quizResponseBase struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	MaxOptions  int       `json:"max_options"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// QuizResponse is the response DTO for quizzes (answers hidden)
type QuizResponse struct {
	quizResponseBase
	Questions []QuestionResponse `json:"questions"`
}

// QuizResponseWithAnswers includes correct answers (for edit mode)
type QuizResponseWithAnswers struct {
	quizResponseBase
	Questions []QuestionResponseWithAnswers `json:"questions"`
}

type SetRatingRequest struct {
	Rating  string   `json:"rating"`
	Reasons []string `json:"reasons,omitempty"`
	Note    *string  `json:"note,omitempty"`
}

type RatingResponse struct {
	Rating        string   `json:"rating"`
	RatingReasons []string `json:"rating_reasons"`
	RatingNote    *string  `json:"rating_note"`
}

// DraftQuizResponse is unsaved quiz content (dry run or Generation), shaped like the edit view without ids.
type DraftQuizResponse struct {
	Title       string                        `json:"title"`
	Description string                        `json:"description"`
	Type        string                        `json:"type"`
	MaxOptions  int                           `json:"max_options"`
	Questions   []QuestionResponseWithAnswers `json:"questions"`
}

// Health check response
type HealthResponse struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}
