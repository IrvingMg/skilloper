package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/jsonutil"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

func escapeLikePattern(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "%", "\\%"), "_", "\\_")
}

const maxBulkQuizIDs = 100

func deduplicateUints(ids []uint) []uint {
	seen := make(map[uint]bool)
	unique := make([]uint, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique
}

type QuizService struct {
	db                *gorm.DB
	log               *zap.Logger
	collectionService *CollectionService
}

func NewQuizService(db *gorm.DB, log *zap.Logger, collectionService *CollectionService) *QuizService {
	return &QuizService{
		db:                db,
		log:               log,
		collectionService: collectionService,
	}
}

type QuizSummaryRow struct {
	models.Quiz
	QuestionCount  int64   `gorm:"column:question_count"`
	CollectionName *string `gorm:"column:collection_name"`
}

func (s *QuizService) GetPaginatedSummaries(params models.PaginationParams, userID uint, isAdmin bool) (models.PaginatedQuizSummaries, error) {
	// When filtering by collection, include quizzes from all descendant collections
	var collectionIDs []uint
	if params.CollectionID != nil {
		collectionIDs = append(collectionIDs, *params.CollectionID)
		if s.collectionService != nil {
			descendantIDs, err := s.collectionService.GetDescendantIDs(*params.CollectionID, userID)
			if err != nil {
				s.log.Warn("Failed to get descendant collection IDs", zap.Uintp("collection_id", params.CollectionID), zap.Error(err))
			} else {
				collectionIDs = append(collectionIDs, descendantIDs...)
			}
		}
	}

	lastScores := s.db.Table("(?) AS ranked", s.completedAttemptsRanked(userID)).
		Select("quiz_id, score AS last_score, completed_at AS last_played_at").
		Where("recency = 1")

	filtered := func() *gorm.DB {
		query := s.db.Table("quizzes").
			Joins("LEFT JOIN (?) AS ls ON ls.quiz_id = quizzes.id", lastScores)
		if !isAdmin {
			query = query.Where("quizzes.user_id = ?", userID)
		}
		if params.Search != "" {
			searchPattern := "%" + escapeLikePattern(strings.ToLower(params.Search)) + "%"
			query = query.Where("LOWER(quizzes.title) LIKE ? ESCAPE '\\'", searchPattern)
		}
		if params.Type != "" {
			query = query.Where("quizzes.type = ?", params.Type)
		}
		if params.CollectionID != nil {
			query = query.Where("quizzes.collection_id IN ?", collectionIDs)
		}
		switch params.LastScore {
		case models.LastScoreNotTried:
			query = query.Where("ls.last_score IS NULL")
		case models.LastScoreLow:
			query = query.Where("ls.last_score < ?", models.LowScoreBelow)
		case models.LastScoreMedium:
			query = query.Where("ls.last_score >= ? AND ls.last_score < ?", models.LowScoreBelow, models.HighScoreFrom)
		case models.LastScoreHigh:
			query = query.Where("ls.last_score >= ?", models.HighScoreFrom)
		}
		return query
	}

	var totalCount int64
	if err := filtered().Count(&totalCount).Error; err != nil {
		return models.PaginatedQuizSummaries{}, apperrors.ErrFetchQuizzesFailed
	}

	var rows []QuizSummaryRow
	questionCounts := s.db.Model(&models.Question{}).
		Select("quiz_id, COUNT(*) as cnt").
		Group("quiz_id")

	result := filtered().
		Select("quizzes.id, quizzes.user_id, quizzes.collection_id, quizzes.title, quizzes.description, quizzes.type, quizzes.max_options, quizzes.created_at, quizzes.updated_at, COALESCE(q.cnt, 0) as question_count, collections.name as collection_name").
		Joins("LEFT JOIN (?) as q ON quizzes.id = q.quiz_id", questionCounts).
		Joins("LEFT JOIN collections ON quizzes.collection_id = collections.id").
		Order(params.GetQuizOrderBy()).
		Limit(params.Limit).
		Offset(params.Offset).
		Find(&rows)

	if result.Error != nil {
		return models.PaginatedQuizSummaries{}, apperrors.ErrFetchQuizzesFailed
	}

	// Batch fetch ancestors for all unique collection IDs
	var ancestorCache map[uint][]models.CollectionBreadcrumb
	if s.collectionService != nil {
		uniqueCollectionIDs := make([]uint, 0)
		seen := make(map[uint]bool)
		for _, row := range rows {
			if row.CollectionID != nil && !seen[*row.CollectionID] {
				uniqueCollectionIDs = append(uniqueCollectionIDs, *row.CollectionID)
				seen[*row.CollectionID] = true
			}
		}
		ancestorCache = s.collectionService.GetAncestorsBatch(uniqueCollectionIDs)
	} else {
		ancestorCache = make(map[uint][]models.CollectionBreadcrumb)
	}

	summaries := make([]models.QuizSummary, 0, len(rows))
	for _, row := range rows {
		var ancestors []models.CollectionBreadcrumb
		if row.CollectionID != nil {
			ancestors = ancestorCache[*row.CollectionID]
		}
		summaries = append(summaries, models.QuizSummary{
			ID:                  row.ID,
			Title:               row.Title,
			Description:         row.Description,
			Type:                row.Type,
			MaxOptions:          row.MaxOptions,
			CreatedAt:           row.CreatedAt,
			UpdatedAt:           row.UpdatedAt,
			QuestionCount:       int(row.QuestionCount),
			CollectionID:        row.CollectionID,
			CollectionName:      row.CollectionName,
			CollectionAncestors: ancestors,
			RecentScores:        []int{},
		})
	}

	if err := s.attachRecentScores(summaries, userID); err != nil {
		return models.PaginatedQuizSummaries{}, apperrors.ErrFetchQuizzesFailed
	}

	return models.NewPaginatedQuizSummaries(summaries, params.Limit, params.Offset, int(totalCount)), nil
}

// completedAttemptsRanked numbers each quiz's completed Attempts by the user, recency 1 being the latest.
func (s *QuizService) completedAttemptsRanked(userID uint) *gorm.DB {
	return s.db.Model(&models.QuizAttempt{}).
		Select("quiz_id, score, completed_at, ROW_NUMBER() OVER (PARTITION BY quiz_id ORDER BY completed_at DESC, id DESC) AS recency").
		Where("user_id = ? AND status = ?", userID, models.AttemptStatusCompleted)
}

func (s *QuizService) attachRecentScores(summaries []models.QuizSummary, userID uint) error {
	if len(summaries) == 0 {
		return nil
	}
	quizIDs := make([]uint, 0, len(summaries))
	for _, summary := range summaries {
		quizIDs = append(quizIDs, summary.ID)
	}

	var recent []struct {
		QuizID      uint
		Score       int
		CompletedAt time.Time
	}
	err := s.db.Table("(?) AS ranked", s.completedAttemptsRanked(userID).Where("quiz_id IN ?", quizIDs)).
		Select("quiz_id, score, completed_at").
		Where("recency <= ?", models.RecentScoresShown).
		Order("recency DESC").
		Find(&recent).Error
	if err != nil {
		return err
	}

	byQuiz := make(map[uint]*models.QuizSummary, len(summaries))
	for i := range summaries {
		byQuiz[summaries[i].ID] = &summaries[i]
	}
	for _, attempt := range recent {
		summary := byQuiz[attempt.QuizID]
		summary.RecentScores = append(summary.RecentScores, attempt.Score)
		summary.LastPlayedAt = &attempt.CompletedAt
	}
	return nil
}

func (s *QuizService) GetByID(id uint, userID uint, isAdmin bool) (*models.QuizResponse, error) {
	var quiz models.Quiz
	result := s.db.Preload("Questions").First(&quiz, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrQuizNotFound
		}
		return nil, apperrors.ErrFetchQuizFailed
	}

	if !isAdmin && quiz.UserID != userID {
		return nil, apperrors.ErrNotQuizOwner
	}

	response := s.convertToResponse(quiz)
	return &response, nil
}

func (s *QuizService) GetByIDWithAnswers(id uint, userID uint, isAdmin bool) (*models.QuizResponseWithAnswers, error) {
	var quiz models.Quiz
	result := s.db.Preload("Questions").First(&quiz, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrQuizNotFound
		}
		return nil, apperrors.ErrFetchQuizFailed
	}

	if !isAdmin && quiz.UserID != userID {
		return nil, apperrors.ErrNotQuizOwner
	}

	response := s.convertToResponseWithAnswers(quiz)
	return &response, nil
}

// prepareQuiz runs the conversion and validation shared by create, dry run and Generations.
func prepareQuiz(req models.CreateQuizRequest) (*models.Quiz, error) {
	if req.Title == "" {
		return nil, apperrors.ErrQuizTitleRequired
	}

	if len(req.Title) > models.MaxTitleLength {
		return nil, apperrors.NewValidationError("TITLE_TOO_LONG",
			fmt.Sprintf("title exceeds %d character limit", models.MaxTitleLength))
	}
	if len(req.Description) > models.MaxDescriptionLength {
		return nil, apperrors.NewValidationError("DESCRIPTION_TOO_LONG",
			fmt.Sprintf("description exceeds %d character limit", models.MaxDescriptionLength))
	}

	if req.Type != models.QuizTypePractice && req.Type != models.QuizTypeExam {
		if req.Type != "" {
			return nil, apperrors.NewValidationError("INVALID_QUIZ_TYPE",
				fmt.Sprintf("type must be '%s' or '%s'", models.QuizTypePractice, models.QuizTypeExam))
		}
		req.Type = models.QuizTypePractice
	}

	maxOptions := normalizeMaxOptions(req.MaxOptions)

	if len(req.Questions) == 0 {
		return nil, apperrors.NewValidationError("NO_QUESTIONS",
			"quiz must have at least one question")
	}
	if len(req.Questions) > models.MaxQuestionsPerQuiz {
		return nil, apperrors.NewValidationError("TOO_MANY_QUESTIONS",
			fmt.Sprintf("quiz has %d questions, maximum is %d", len(req.Questions), models.MaxQuestionsPerQuiz))
	}

	quiz := &models.Quiz{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		MaxOptions:  maxOptions,
	}

	for i, qReq := range req.Questions {
		vq, err := validateAndPrepareQuestion(qReq, i, maxOptions)
		if err != nil {
			return nil, err
		}
		quiz.Questions = append(quiz.Questions, vq.toQuestion(0))
	}

	return quiz, nil
}

func normalizeMaxOptions(maxOptions int) int {
	if maxOptions == 0 {
		return models.DefaultMaxOptions
	}
	return min(max(maxOptions, models.MinOptionsLimit), models.MaxOptionsLimit)
}

// DryRun validates a quiz exactly as Create would and returns it as a Draft without saving.
func (s *QuizService) DryRun(req models.CreateQuizRequest) (*models.DraftQuizResponse, error) {
	quiz, err := prepareQuiz(req)
	if err != nil {
		return nil, err
	}
	draft := s.toDraft(*quiz)
	return &draft, nil
}

func (s *QuizService) toDraft(quiz models.Quiz) models.DraftQuizResponse {
	full := s.convertToResponseWithAnswers(quiz)
	return models.DraftQuizResponse{
		Title:       full.Title,
		Description: full.Description,
		Type:        full.Type,
		MaxOptions:  full.MaxOptions,
		Questions:   full.Questions,
	}
}

func (s *QuizService) Create(req models.CreateQuizRequest, userID uint) (*models.QuizResponse, error) {
	quiz, err := prepareQuiz(req)
	if err != nil {
		return nil, err
	}
	quiz.UserID = userID
	quiz.CollectionID = req.CollectionID
	keepRatedAt(nil, quiz.Questions)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if req.CollectionID != nil {
			if err := checkCollectionOwner(tx, *req.CollectionID, userID); err != nil {
				return err
			}
		}
		var gen *models.Generation
		if req.GenerationID != nil {
			if gen, err = savableGeneration(tx, *req.GenerationID, userID); err != nil {
				return err
			}
		}
		if err := tx.Create(quiz).Error; err != nil {
			return apperrors.ErrCreateQuizFailed
		}
		if gen != nil {
			if err := tx.Model(gen).Update("saved", true).Error; err != nil {
				return apperrors.ErrCreateQuizFailed
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	response := s.convertToResponse(*quiz)
	return &response, nil
}

// savableGeneration returns the caller's completed, unsaved new-quiz Generation.
func savableGeneration(tx *gorm.DB, id, userID uint) (*models.Generation, error) {
	var gen models.Generation
	if err := tx.Omit("draft").Where("id = ? AND user_id = ? AND kind = ?", id, userID, models.GenerationKindNew).First(&gen).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrGenerationNotFound
		}
		return nil, apperrors.ErrFetchQuizFailed
	}
	if gen.Status != models.GenerationStatusCompleted {
		return nil, apperrors.ErrGenerationNotCompleted
	}
	if gen.Saved {
		return nil, apperrors.ErrGenerationAlreadySaved
	}
	return &gen, nil
}

func checkCollectionOwner(tx *gorm.DB, collectionID, userID uint) error {
	var collection models.Collection
	if err := tx.First(&collection, collectionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrCollectionNotFound
		}
		return apperrors.ErrFetchCollectionsFailed
	}
	if collection.UserID != userID {
		return apperrors.ErrNotCollectionOwner
	}
	return nil
}

func (s *QuizService) Update(id uint, req models.CreateQuizRequest, userID uint, isAdmin bool) (*models.QuizResponse, error) {
	prepared, err := prepareQuiz(req)
	if err != nil {
		return nil, err
	}

	var quiz models.Quiz
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&quiz, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.ErrQuizNotFound
			}
			return apperrors.ErrFetchQuizFailed
		}

		if !isAdmin && quiz.UserID != userID {
			return apperrors.ErrNotQuizOwner
		}

		quiz.Title = prepared.Title
		quiz.Description = prepared.Description
		quiz.Type = prepared.Type
		quiz.MaxOptions = prepared.MaxOptions

		var old []models.Question
		if err := tx.Where("quiz_id = ?", quiz.ID).Find(&old).Error; err != nil {
			return apperrors.ErrFetchQuizFailed
		}
		if err := writeFeedbackLog(tx, quiz.UserID, fixedQuestions(old, prepared.Questions)); err != nil {
			return apperrors.ErrUpdateQuizFailed
		}
		keepRatedAt(old, prepared.Questions)

		if err := tx.Where("quiz_id = ?", quiz.ID).Delete(&models.Question{}).Error; err != nil {
			return apperrors.ErrDeleteQuestionsFailed
		}

		for _, question := range prepared.Questions {
			question.QuizID = quiz.ID
			if err := tx.Create(&question).Error; err != nil {
				return apperrors.ErrCreateQuestionFailed
			}
		}

		if err := tx.Save(&quiz).Error; err != nil {
			return apperrors.ErrUpdateQuizFailed
		}

		if err := tx.Model(&models.QuizAttempt{}).Where("quiz_id = ?", quiz.ID).Update("quiz_title", quiz.Title).Error; err != nil {
			return apperrors.ErrUpdateQuizFailed
		}

		if err := tx.Preload("Questions").First(&quiz, id).Error; err != nil {
			return apperrors.ErrFetchQuizFailed
		}

		return nil
	})

	if err != nil {
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperrors.NewDatabaseError("UPDATE_QUIZ_FAILED", "Failed to update quiz", err)
	}

	response := s.convertToResponse(quiz)
	return &response, nil
}

func (s *QuizService) Delete(id uint, userID uint, isAdmin bool) error {
	var quiz models.Quiz
	if err := s.db.First(&quiz, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrQuizNotFound
		}
		return apperrors.ErrFetchQuizFailed
	}

	if !isAdmin && quiz.UserID != userID {
		return apperrors.ErrNotQuizOwner
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		// Delete attempt answers for attempts on this quiz
		if err := tx.Exec(`
			DELETE FROM attempt_answers
			WHERE attempt_id IN (
				SELECT id FROM quiz_attempts WHERE quiz_id = ?
			)
		`, id).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete quiz attempts for this quiz
		if err := tx.Where("quiz_id = ?", id).Delete(&models.QuizAttempt{}).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete questions
		if err := tx.Where("quiz_id = ?", id).Delete(&models.Question{}).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete the quiz
		if err := tx.Delete(&quiz).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}
		return nil
	})
}

func (s *QuizService) SetCollection(quizID uint, collectionID *uint, userID uint, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var quiz models.Quiz
		if err := tx.First(&quiz, quizID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.ErrQuizNotFound
			}
			return apperrors.ErrFetchQuizFailed
		}

		if !isAdmin && quiz.UserID != userID {
			return apperrors.ErrNotQuizOwner
		}

		if collectionID != nil {
			var collection models.Collection
			if err := tx.First(&collection, *collectionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return apperrors.ErrCollectionNotFound
				}
				return apperrors.ErrFetchCollectionsFailed
			}
			if !isAdmin && collection.UserID != userID {
				return apperrors.ErrNotCollectionOwner
			}
		}

		if err := tx.Model(&quiz).Update("collection_id", collectionID).Error; err != nil {
			return apperrors.ErrUpdateQuizCollectionFailed
		}

		return nil
	})
}

func (s *QuizService) BulkSetCollection(quizIDs []uint, collectionID *uint, userID uint, isAdmin bool) error {
	if len(quizIDs) == 0 {
		return apperrors.NewValidationError("NO_QUIZ_IDS", "at least one quiz ID is required")
	}

	quizIDs = deduplicateUints(quizIDs)

	if len(quizIDs) > maxBulkQuizIDs {
		return apperrors.NewValidationError("TOO_MANY_QUIZ_IDS",
			fmt.Sprintf("maximum %d quizzes per request", maxBulkQuizIDs))
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		// Verify collection exists and user owns it (if not nil)
		if collectionID != nil {
			var collection models.Collection
			if err := tx.First(&collection, *collectionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return apperrors.ErrCollectionNotFound
				}
				return apperrors.ErrFetchCollectionsFailed
			}
			if !isAdmin && collection.UserID != userID {
				return apperrors.ErrNotCollectionOwner
			}
		}

		// Verify all quizzes exist and user owns them
		var quizzes []models.Quiz
		if err := tx.Where("id IN ?", quizIDs).Find(&quizzes).Error; err != nil {
			return apperrors.ErrFetchQuizzesFailed
		}

		if len(quizzes) != len(quizIDs) {
			return apperrors.ErrQuizNotFound
		}

		for _, quiz := range quizzes {
			if !isAdmin && quiz.UserID != userID {
				return apperrors.ErrNotQuizOwner
			}
		}

		// Update all quizzes in a single query
		if err := tx.Model(&models.Quiz{}).Where("id IN ?", quizIDs).Update("collection_id", collectionID).Error; err != nil {
			return apperrors.ErrUpdateQuizCollectionFailed
		}

		return nil
	})
}

func (s *QuizService) BulkDelete(quizIDs []uint, userID uint, isAdmin bool) error {
	if len(quizIDs) == 0 {
		return apperrors.NewValidationError("NO_QUIZ_IDS", "at least one quiz ID is required")
	}

	quizIDs = deduplicateUints(quizIDs)

	if len(quizIDs) > maxBulkQuizIDs {
		return apperrors.NewValidationError("TOO_MANY_QUIZ_IDS",
			fmt.Sprintf("maximum %d quizzes per request", maxBulkQuizIDs))
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		// Verify all quizzes exist and user owns them
		var quizzes []models.Quiz
		if err := tx.Where("id IN ?", quizIDs).Find(&quizzes).Error; err != nil {
			return apperrors.ErrFetchQuizzesFailed
		}

		if len(quizzes) != len(quizIDs) {
			return apperrors.ErrQuizNotFound
		}

		for _, quiz := range quizzes {
			if !isAdmin && quiz.UserID != userID {
				return apperrors.ErrNotQuizOwner
			}
		}

		// Delete attempt answers for attempts on these quizzes
		if err := tx.Exec(`
			DELETE FROM attempt_answers
			WHERE attempt_id IN (
				SELECT id FROM quiz_attempts WHERE quiz_id IN ?
			)
		`, quizIDs).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete quiz attempts for these quizzes
		if err := tx.Where("quiz_id IN ?", quizIDs).Delete(&models.QuizAttempt{}).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete all questions for these quizzes
		if err := tx.Where("quiz_id IN ?", quizIDs).Delete(&models.Question{}).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		// Delete all quizzes
		if err := tx.Where("id IN ?", quizIDs).Delete(&models.Quiz{}).Error; err != nil {
			return apperrors.ErrDeleteQuizFailed
		}

		return nil
	})
}

// ParseImportFile converts an uploaded file in either import format into a create request.
func (s *QuizService) ParseImportFile(file *multipart.FileHeader) (*models.CreateQuizRequest, error) {
	if file.Size > models.MaxImportFileSize {
		return nil, apperrors.NewValidationError("FILE_TOO_LARGE", "file exceeds 10MB limit")
	}

	src, err := file.Open()
	if err != nil {
		return nil, apperrors.ErrFileOpenFailed
	}
	defer func() {
		_ = src.Close()
	}()

	fileContent, err := io.ReadAll(io.LimitReader(src, models.MaxImportFileSize))
	if err != nil {
		return nil, apperrors.ErrFileReadFailed
	}

	registry := NewParserRegistry()
	req, formatType, err := registry.Parse(fileContent, ParserMetadata{Filename: file.Filename})
	if err != nil {
		if formatType == models.FormatJSON {
			errMsg := err.Error()
			if strings.HasPrefix(errMsg, "invalid JSON:") || strings.HasPrefix(errMsg, "invalid internal format JSON:") {
				errorInfo := jsonutil.ParseJSONError(err, fileContent, file.Filename)
				return nil, apperrors.NewValidationError("INVALID_JSON_FORMAT", errorInfo.Message)
			}
			return nil, apperrors.NewValidationError("INVALID_JSON_FORMAT", errMsg)
		}
		return nil, apperrors.NewValidationError("INVALID_FILE_FORMAT", err.Error())
	}
	return req, nil
}

func (s *QuizService) ImportFromFile(file *multipart.FileHeader, userID uint) (*models.QuizSummary, error) {
	req, err := s.ParseImportFile(file)
	if err != nil {
		return nil, err
	}

	quizResponse, err := s.Create(*req, userID)
	if err != nil {
		return nil, err
	}

	summary := &models.QuizSummary{
		ID:            quizResponse.ID,
		Title:         quizResponse.Title,
		Description:   quizResponse.Description,
		Type:          quizResponse.Type,
		MaxOptions:    quizResponse.MaxOptions,
		CreatedAt:     quizResponse.CreatedAt,
		UpdatedAt:     quizResponse.UpdatedAt,
		QuestionCount: len(quizResponse.Questions),
	}

	return summary, nil
}

func (s *QuizService) parseStringArrayJSON(jsonStr string) []string {
	if jsonStr == "" {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		s.log.Warn("Failed to parse string array JSON",
			zap.String("json", jsonStr),
			zap.Error(err))
		return []string{}
	}
	return result
}

func (s *QuizService) parseCorrectAnswersJSON(answersJSON string) []int {
	if answersJSON == "" {
		return []int{}
	}
	var answers []int
	if err := json.Unmarshal([]byte(answersJSON), &answers); err != nil {
		s.log.Warn("Failed to parse correct answers JSON",
			zap.String("json", answersJSON),
			zap.Error(err))
		return []int{}
	}
	return answers
}

func (s *QuizService) parse2DStringArrayJSON(jsonStr string) [][]string {
	if jsonStr == "" {
		return [][]string{}
	}
	var result [][]string
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		s.log.Warn("Failed to parse 2D string array JSON",
			zap.String("json", jsonStr),
			zap.Error(err))
		return [][]string{}
	}
	return result
}

type validatedQuestion struct {
	questionType             string
	questionText             string
	code                     string
	language                 string
	explanation              string
	optionsJSON              string
	alternativeQuestionsJSON string
	extraWrongAnswersJSON    string
	optionWordingsJSON       string
	correctAnswersJSON       string // JSON []int
	rating                   normalizedRating
}

type normalizedRating struct {
	rating  *string
	reasons string // JSON []string, empty without reasons
	note    *string
}

// normalizeRating validates a Rating; reasons and a note are kept only with a thumbs down.
func normalizeRating(rating *string, reasons []string, note *string) (normalizedRating, error) {
	if rating == nil || *rating == "" {
		return normalizedRating{}, nil
	}
	if *rating != models.RatingUp && *rating != models.RatingDown {
		return normalizedRating{}, apperrors.ErrInvalidRating
	}
	if *rating == models.RatingUp {
		return normalizedRating{rating: rating}, nil
	}
	seen := make(map[string]bool, len(reasons))
	codes := make([]string, 0, len(reasons))
	for _, code := range reasons {
		if models.RatingReasonLabel(code) == "" {
			return normalizedRating{}, apperrors.ErrInvalidRating
		}
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	out := normalizedRating{rating: rating}
	if len(codes) > 0 {
		b, err := json.Marshal(codes)
		if err != nil {
			return normalizedRating{}, apperrors.ErrInvalidRating
		}
		out.reasons = string(b)
	}
	if note != nil && strings.TrimSpace(*note) != "" {
		if len(*note) > models.MaxRatingNoteLength {
			return normalizedRating{}, apperrors.ErrRatingNoteTooLong
		}
		out.note = note
	}
	return out, nil
}

// checkVarietyLimits checks the alternative wordings and extra wrong answers against the per-question limits.
func checkVarietyLimits(qReq models.QuestionRequest, index int) error {
	if len(qReq.AlternativeQuestions) > models.MaxAlternativeQuestions {
		return apperrors.NewValidationError("TOO_MANY_ALTERNATIVE_QUESTIONS",
			fmt.Sprintf("Question %d has %d alternative questions, maximum is %d", index+1, len(qReq.AlternativeQuestions), models.MaxAlternativeQuestions))
	}
	if len(qReq.ExtraWrongAnswers) > models.MaxExtraWrongAnswers {
		return apperrors.NewValidationError("TOO_MANY_EXTRA_WRONG_ANSWERS",
			fmt.Sprintf("Question %d has %d extra wrong answers, maximum is %d", index+1, len(qReq.ExtraWrongAnswers), models.MaxExtraWrongAnswers))
	}
	if len(qReq.OptionWordings) > len(qReq.Options) {
		return apperrors.NewValidationError("OPTION_WORDINGS_LENGTH",
			fmt.Sprintf("option_wordings has %d entries but only %d options exist", len(qReq.OptionWordings), len(qReq.Options)))
	}
	return nil
}

func validateAndPrepareQuestion(qReq models.QuestionRequest, index int, maxOptions int) (*validatedQuestion, error) {
	if qReq.Question == "" {
		return nil, apperrors.NewValidationError(apperrors.ErrQuestionTextRequired.Code,
			fmt.Sprintf("Question %d is missing required text", index+1))
	}

	questionType := qReq.QuestionType
	if questionType == "" {
		questionType = models.QuestionTypeSingleChoice
	}

	if questionType != models.QuestionTypeSingleChoice && questionType != models.QuestionTypeMultipleChoice {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidQuestionType.Code,
			fmt.Sprintf("Question %d has invalid type '%s'. Must be 'single_choice' or 'multiple_choice'", index+1, questionType))
	}

	if len(qReq.Options) < models.MinOptionsLimit {
		return nil, apperrors.NewValidationError(apperrors.ErrQuestionOptionsRequired.Code,
			fmt.Sprintf("Question %d requires at least %d options", index+1, models.MinOptionsLimit))
	}

	if len(qReq.Options) > maxOptions {
		return nil, apperrors.NewValidationError(apperrors.ErrTooManyOptions.Code,
			fmt.Sprintf("Question has %d options but quiz max_options is %d", len(qReq.Options), maxOptions))
	}

	if err := checkVarietyLimits(qReq, index); err != nil {
		return nil, err
	}

	optionBytes, err := json.Marshal(qReq.Options)
	if err != nil {
		return nil, apperrors.ErrInvalidOptionsFormat
	}

	vq := &validatedQuestion{
		questionType: questionType,
		questionText: qReq.Question,
		code:         qReq.Code,
		language:     qReq.Language,
		explanation:  qReq.Explanation,
		optionsJSON:  string(optionBytes),
	}

	if len(qReq.AlternativeQuestions) > 0 {
		b, err := json.Marshal(qReq.AlternativeQuestions)
		if err != nil {
			return nil, apperrors.ErrInvalidOptionsFormat
		}
		vq.alternativeQuestionsJSON = string(b)
	}

	if len(qReq.ExtraWrongAnswers) > 0 {
		b, err := json.Marshal(qReq.ExtraWrongAnswers)
		if err != nil {
			return nil, apperrors.ErrInvalidOptionsFormat
		}
		vq.extraWrongAnswersJSON = string(b)
	}

	if len(qReq.OptionWordings) > 0 {
		b, err := json.Marshal(qReq.OptionWordings)
		if err != nil {
			return nil, apperrors.ErrInvalidOptionsFormat
		}
		vq.optionWordingsJSON = string(b)
	}

	// Validate correct_answers
	if len(qReq.CorrectAnswers) == 0 {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidCorrectAnswer.Code,
			fmt.Sprintf("Question %d is missing required correct_answers", index+1))
	}

	// For single_choice, ensure exactly one answer
	if questionType == models.QuestionTypeSingleChoice && len(qReq.CorrectAnswers) > 1 {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidCorrectAnswer.Code,
			fmt.Sprintf("Question %d (single_choice) must have exactly one correct answer, got %d", index+1, len(qReq.CorrectAnswers)))
	}

	seenAnswers := make(map[int]bool)
	for _, answer := range qReq.CorrectAnswers {
		if seenAnswers[answer] {
			return nil, apperrors.NewValidationError("DUPLICATE_ANSWER",
				fmt.Sprintf("Question %d has duplicate correct answer index: %d", index+1, answer))
		}
		seenAnswers[answer] = true
		if answer < 0 || answer >= len(qReq.Options) {
			return nil, apperrors.NewValidationError(apperrors.ErrInvalidCorrectAnswer.Code,
				fmt.Sprintf("Question %d has invalid correct_answers indices. All indices must be between 0 and %d", index+1, len(qReq.Options)-1))
		}
	}
	correctAnswersBytes, err := json.Marshal(qReq.CorrectAnswers)
	if err != nil {
		return nil, apperrors.ErrInvalidOptionsFormat
	}
	vq.correctAnswersJSON = string(correctAnswersBytes)

	vq.rating, err = normalizeRating(qReq.Rating, qReq.RatingReasons, qReq.RatingNote)
	if err != nil {
		return nil, err
	}

	return vq, nil
}

func (vq *validatedQuestion) toQuestion(quizID uint) models.Question {
	return models.Question{
		QuizID:               quizID,
		QuestionType:         vq.questionType,
		QuestionText:         vq.questionText,
		AlternativeQuestions: vq.alternativeQuestionsJSON,
		Code:                 vq.code,
		Language:             vq.language,
		Options:              vq.optionsJSON,
		ExtraWrongAnswers:    vq.extraWrongAnswersJSON,
		CorrectAnswers:       vq.correctAnswersJSON,
		OptionWordings:       vq.optionWordingsJSON,
		Explanation:          vq.explanation,
		Rating:               vq.rating.rating,
		RatingReasons:        vq.rating.reasons,
		RatingNote:           vq.rating.note,
	}
}

func (s *QuizService) convertToResponse(q models.Quiz) models.QuizResponse {
	questions := make([]models.QuestionResponse, 0, len(q.Questions))

	for _, question := range q.Questions {
		options := s.parseStringArrayJSON(question.Options)

		qr := models.QuestionResponse{}
		qr.ID = question.ID
		qr.QuestionType = question.QuestionType
		qr.Question = question.QuestionText
		qr.Code = question.Code
		qr.Language = question.Language
		qr.Options = options
		qr.Explanation = question.Explanation
		qr.Rating = question.Rating
		qr.RatingReasons = parseReasonCodes(question.RatingReasons)
		qr.RatingNote = question.RatingNote
		questions = append(questions, qr)
	}

	resp := models.QuizResponse{}
	resp.ID = q.ID
	resp.Title = q.Title
	resp.Description = q.Description
	resp.Type = q.Type
	resp.MaxOptions = q.MaxOptions
	resp.CreatedAt = q.CreatedAt
	resp.UpdatedAt = q.UpdatedAt
	resp.Questions = questions
	return resp
}

func (s *QuizService) convertToResponseWithAnswers(q models.Quiz) models.QuizResponseWithAnswers {
	questions := make([]models.QuestionResponseWithAnswers, 0, len(q.Questions))

	for _, question := range q.Questions {
		options := s.parseStringArrayJSON(question.Options)
		correctAnswers := s.parseCorrectAnswersJSON(question.CorrectAnswers)

		qr := models.QuestionResponseWithAnswers{}
		qr.ID = question.ID
		qr.QuestionType = question.QuestionType
		qr.Question = question.QuestionText
		qr.Code = question.Code
		qr.Language = question.Language
		qr.Options = options
		qr.Explanation = question.Explanation
		qr.CorrectAnswers = correctAnswers
		qr.AlternativeQuestions = s.parseStringArrayJSON(question.AlternativeQuestions)
		qr.ExtraWrongAnswers = s.parseStringArrayJSON(question.ExtraWrongAnswers)
		qr.OptionWordings = s.parse2DStringArrayJSON(question.OptionWordings)
		qr.Rating = question.Rating
		qr.RatingReasons = parseReasonCodes(question.RatingReasons)
		qr.RatingNote = question.RatingNote
		questions = append(questions, qr)
	}

	resp := models.QuizResponseWithAnswers{}
	resp.ID = q.ID
	resp.Title = q.Title
	resp.Description = q.Description
	resp.Type = q.Type
	resp.MaxOptions = q.MaxOptions
	resp.CreatedAt = q.CreatedAt
	resp.UpdatedAt = q.UpdatedAt
	resp.Questions = questions
	return resp
}

func (s *QuizService) ownedQuestion(quizID, questionID, userID uint) (*models.Question, error) {
	var quiz models.Quiz
	if err := s.db.First(&quiz, quizID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrQuizNotFound
		}
		return nil, apperrors.ErrFetchQuizFailed
	}
	if quiz.UserID != userID {
		return nil, apperrors.ErrNotQuizOwner
	}
	var question models.Question
	if err := s.db.Where("id = ? AND quiz_id = ?", questionID, quizID).First(&question).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrQuestionNotFound
		}
		return nil, apperrors.ErrFetchQuestionFailed
	}
	return &question, nil
}

// parseReasonCodes reads stored reason codes; it never returns nil, so they encode as a list.
func parseReasonCodes(stored string) []string {
	codes := []string{}
	if stored != "" {
		_ = json.Unmarshal([]byte(stored), &codes)
	}
	return codes
}

// SetRating sets the owner's Rating on a question.
func (s *QuizService) SetRating(quizID, questionID, userID uint, req models.SetRatingRequest) (*models.RatingResponse, error) {
	rating, err := normalizeRating(&req.Rating, req.Reasons, req.Note)
	if err != nil {
		return nil, err
	}
	if rating.rating == nil {
		return nil, apperrors.ErrInvalidRating
	}
	question, err := s.ownedQuestion(quizID, questionID, userID)
	if err != nil {
		return nil, err
	}
	if err := s.db.Model(question).UpdateColumns(map[string]any{
		"rating": rating.rating, "rating_reasons": rating.reasons, "rating_note": rating.note, "rated_at": time.Now(),
	}).Error; err != nil {
		return nil, apperrors.ErrUpdateRatingFailed
	}
	return &models.RatingResponse{Rating: *rating.rating, RatingReasons: parseReasonCodes(rating.reasons), RatingNote: rating.note}, nil
}

// ClearRating removes the owner's Rating from a question.
func (s *QuizService) ClearRating(quizID, questionID, userID uint) error {
	question, err := s.ownedQuestion(quizID, questionID, userID)
	if err != nil {
		return err
	}
	if err := s.db.Model(question).UpdateColumns(map[string]any{"rating": nil, "rating_reasons": "", "rating_note": nil, "rated_at": nil}).Error; err != nil {
		return apperrors.ErrUpdateRatingFailed
	}
	return nil
}
