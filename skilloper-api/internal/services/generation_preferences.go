package services

import (
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/generator"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// generationUser returns the user when they may generate on this server.
func (s *GenerationService) generationUser(userID uint) (*models.User, error) {
	if !s.cfg.Enabled || s.generator == nil {
		return nil, apperrors.ErrGenerationDisabled
	}
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, apperrors.ErrUnauthorized
	}
	if !user.IsPremium() {
		return nil, apperrors.ErrPremiumRequired
	}
	return &user, nil
}

// Preferences returns the user's generation preferences and what their Ratings add to the prompt.
func (s *GenerationService) Preferences(userID uint) (*models.GenerationPreferencesResponse, error) {
	user, err := s.generationUser(userID)
	if err != nil {
		return nil, err
	}
	in, err := s.learnedFromRatings(userID, ratingScope{})
	if err != nil {
		return nil, err
	}
	return &models.GenerationPreferencesResponse{
		Instructions:     user.GenerationInstructions,
		LearnFromRatings: user.LearnFromRatings,
		Preview:          generator.RatingsPreview(in),
	}, nil
}

func (s *GenerationService) UpdatePreferences(userID uint, req models.GenerationPreferencesRequest) (*models.GenerationPreferencesResponse, error) {
	if _, err := s.generationUser(userID); err != nil {
		return nil, err
	}
	instructions := strings.TrimSpace(req.Instructions)
	if utf8.RuneCountInString(instructions) > models.MaxGenerationInstructionsLength {
		return nil, apperrors.ErrInstructionsTooLong
	}
	if err := s.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]any{
		"generation_instructions": instructions,
		"learn_from_ratings":      req.LearnFromRatings,
	}).Error; err != nil {
		return nil, apperrors.ErrGenerationStoreFailed
	}
	return s.Preferences(userID)
}

// ClearFeedbackLog forgets what was learned from the user's fixed questions.
func (s *GenerationService) ClearFeedbackLog(userID uint) error {
	if _, err := s.generationUser(userID); err != nil {
		return err
	}
	if err := s.db.Where("user_id = ?", userID).Delete(&models.FeedbackLogEntry{}).Error; err != nil {
		return apperrors.ErrGenerationStoreFailed
	}
	return nil
}

// ratingScope names the quiz a Generation is for, whose Ratings are not "other quizzes".
type ratingScope struct {
	quizID       *uint
	collectionID *uint
}

// resolveRatingScope checks the quiz or collection a Generation names; a quiz's own collection wins.
func resolveRatingScope(tx *gorm.DB, userID uint, req models.CreateGenerationRequest) (ratingScope, error) {
	scope := ratingScope{collectionID: req.CollectionID}
	if req.QuizID != nil {
		var quiz models.Quiz
		if err := tx.Select("id", "user_id", "collection_id").First(&quiz, *req.QuizID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return scope, apperrors.ErrQuizNotFound
			}
			return scope, apperrors.ErrFetchQuizFailed
		}
		if quiz.UserID != userID {
			return scope, apperrors.ErrNotQuizOwner
		}
		scope.quizID = &quiz.ID
		scope.collectionID = quiz.CollectionID
	}
	if scope.collectionID != nil && req.QuizID == nil {
		if err := checkCollectionOwner(tx, *scope.collectionID, userID); err != nil {
			return scope, err
		}
	}
	return scope, nil
}

type datedNote struct {
	note string
	at   time.Time
}

// learnedFromRatings builds what the user's Ratings outside the scope's quiz and the feedback log teach.
func (s *GenerationService) learnedFromRatings(userID uint, scope ratingScope) (generator.Input, error) {
	var in generator.Input

	var disliked []models.Question
	if err := s.otherQuestions(userID, scope).
		Select("questions.rating_reasons", "questions.rating_note", "questions.updated_at").
		Where("questions.rating = ?", models.RatingDown).
		Find(&disliked).Error; err != nil {
		return in, apperrors.ErrGenerationStoreFailed
	}
	var logged []models.FeedbackLogEntry
	if err := s.db.Where("user_id = ?", userID).Find(&logged).Error; err != nil {
		return in, apperrors.ErrGenerationStoreFailed
	}

	counts := map[string]int{}
	var notes []datedNote
	for _, q := range disliked {
		for _, code := range parseReasonCodes(q.RatingReasons) {
			counts[code]++
		}
		if q.RatingNote != nil {
			notes = append(notes, datedNote{*q.RatingNote, q.UpdatedAt})
		}
	}
	for _, e := range logged {
		for _, code := range parseReasonCodes(e.Reasons) {
			counts[code]++
		}
		if e.Note != "" {
			notes = append(notes, datedNote{e.Note, e.CreatedAt})
		}
	}
	in.UsualDislikes = usualDislikes(counts, notes)

	liked, err := s.likedElsewhere(userID, scope)
	if err != nil {
		return in, err
	}
	in.LikedElsewhere = liked
	return in, nil
}

func usualDislikes(counts map[string]int, notes []datedNote) generator.UsualDislikes {
	var d generator.UsualDislikes
	for _, code := range models.RatingReasonCodes {
		if counts[code] > 0 {
			d.Counts = append(d.Counts, generator.ReasonCount{Label: models.RatingReasonLabel(code), Count: counts[code]})
		}
	}
	sort.SliceStable(d.Counts, func(i, j int) bool { return d.Counts[i].Count > d.Counts[j].Count })
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].at.After(notes[j].at) })
	for _, n := range notes[:min(len(notes), models.MaxUsualDislikeNotes)] {
		d.Notes = append(d.Notes, n.note)
	}
	return d
}

// otherQuestions queries the user's questions outside the scope's quiz.
func (s *GenerationService) otherQuestions(userID uint, scope ratingScope) *gorm.DB {
	query := s.db.Model(&models.Question{}).
		Joins("JOIN quizzes ON quizzes.id = questions.quiz_id").
		Where("quizzes.user_id = ?", userID)
	if scope.quizID != nil {
		query = query.Where("quizzes.id <> ?", *scope.quizID)
	}
	return query
}

// likedElsewhere picks thumbs-up questions from other quizzes: the same collection first, then any, newest first.
func (s *GenerationService) likedElsewhere(userID uint, scope ratingScope) ([]models.SimplifiedQuestion, error) {
	var picked []models.Question
	newestLiked := func() *gorm.DB {
		return s.otherQuestions(userID, scope).
			Select("questions.*").
			Where("questions.rating = ?", models.RatingUp).
			Order("questions.updated_at DESC, questions.id DESC")
	}
	if scope.collectionID != nil {
		if err := newestLiked().Where("quizzes.collection_id = ?", *scope.collectionID).
			Limit(models.MaxLikedFromOtherQuizzes).Find(&picked).Error; err != nil {
			return nil, apperrors.ErrGenerationStoreFailed
		}
	}
	if len(picked) < models.MaxLikedFromOtherQuizzes {
		var rest []models.Question
		query := newestLiked().Limit(models.MaxLikedFromOtherQuizzes - len(picked))
		if scope.collectionID != nil {
			query = query.Where("quizzes.collection_id IS NULL OR quizzes.collection_id <> ?", *scope.collectionID)
		}
		if err := query.Find(&rest).Error; err != nil {
			return nil, apperrors.ErrGenerationStoreFailed
		}
		picked = append(picked, rest...)
	}

	out := make([]models.SimplifiedQuestion, 0, len(picked))
	for _, q := range picked {
		out = append(out, s.storedToSimplified(q))
	}
	return out, nil
}

func (s *GenerationService) storedToSimplified(q models.Question) models.SimplifiedQuestion {
	qs := s.quizService
	return models.SimplifiedQuestion{
		Question:             q.QuestionText,
		QuestionType:         q.QuestionType,
		AlternativeQuestions: qs.parseStringArrayJSON(q.AlternativeQuestions),
		Options:              qs.parseStringArrayJSON(q.Options),
		ExtraWrongAnswers:    qs.parseStringArrayJSON(q.ExtraWrongAnswers),
		Answer:               oneBasedAnswers(qs.parseCorrectAnswersJSON(q.CorrectAnswers)),
		OptionWordings:       qs.parse2DStringArrayJSON(q.OptionWordings),
		Explanation:          q.Explanation,
		Code:                 q.Code,
		Language:             q.Language,
	}
}
