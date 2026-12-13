package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/generator"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const (
	generationTimeout = 5 * time.Minute
	// promptMargin is what the prompt may hold beyond the Study Notes limit.
	promptMargin        = 50 * 1024
	generationRetention = 7 * 24 * time.Hour
	quotaWindow         = 24 * time.Hour

	errGenerationInterrupted = "Generation was interrupted by a server restart, please try again"
	errGenerationProvider    = "The question generator failed, please try again"
	errGenerationNoValid     = "No valid questions were generated, please try again"
)

const statusColumn = "status"

func failedUpdate(message string) map[string]any {
	return map[string]any{statusColumn: models.GenerationStatusFailed, "error": message}
}

var (
	markdownImagePattern    = regexp.MustCompile(`!\[[^\]]*\](\([^)]*\)|\[[^\]]*\])`)
	htmlImagePattern        = regexp.MustCompile(`(?i)<img\b[^>]*>`)
	base64DataURIPattern    = regexp.MustCompile(`data:[\w.+-]+/[\w.+-]+;base64,[A-Za-z0-9+/=\s]*`)
	excessBlankLinesPattern = regexp.MustCompile(`\n{3,}`)
)

// stripImages removes Markdown/HTML images and base64 data URIs; only text is sent to the LLM.
func stripImages(notes string) (string, bool) {
	stripped := markdownImagePattern.ReplaceAllString(notes, "")
	stripped = htmlImagePattern.ReplaceAllString(stripped, "")
	stripped = base64DataURIPattern.ReplaceAllString(stripped, "")
	if stripped == notes {
		return notes, false
	}
	return excessBlankLinesPattern.ReplaceAllString(stripped, "\n\n"), true
}

// GenerationService carries out Generations in the background of the API process (ADR 0002).
type GenerationService struct {
	db          *gorm.DB
	log         *zap.Logger
	cfg         config.GenerationConfig
	settings    *SettingsService
	generator   generator.QuizGenerator
	quizService *QuizService
	inFlight    sync.WaitGroup
}

func NewGenerationService(db *gorm.DB, log *zap.Logger, cfg config.GenerationConfig, settings *SettingsService, gen generator.QuizGenerator, quizService *QuizService) *GenerationService {
	return &GenerationService{db: db, log: log, cfg: cfg, settings: settings, generator: gen, quizService: quizService}
}

// Wait blocks until in-flight Generations finish.
func (s *GenerationService) Wait() {
	s.inFlight.Wait()
}

// RecoverAndCleanup fails Generations interrupted by a restart and deletes expired ones.
func (s *GenerationService) RecoverAndCleanup() {
	result := s.db.Model(&models.Generation{}).
		Where("status = ?", models.GenerationStatusPending).
		Updates(failedUpdate(errGenerationInterrupted))
	if result.Error != nil {
		s.log.Error("Failed to mark interrupted generations", zap.Error(result.Error))
	} else if result.RowsAffected > 0 {
		s.log.Warn("Marked interrupted generations as failed", zap.Int64("count", result.RowsAffected))
	}
	s.deleteExpired()
}

func (s *GenerationService) deleteExpired() {
	cutoff := time.Now().Add(-generationRetention)
	if err := s.db.Unscoped().Where("created_at < ?", cutoff).Delete(&models.Generation{}).Error; err != nil {
		s.log.Error("Failed to delete expired generations", zap.Error(err))
	}
}

type generationRequest struct {
	model string
	input generator.Input
	draft models.DraftQuizResponse
}

func (s *GenerationService) Create(userID uint, req models.CreateGenerationRequest) (*models.GenerationResponse, error) {
	user, err := s.generationUser(userID)
	if err != nil {
		return nil, err
	}
	// One read of the settings, so a change during this request can't mix old and new limits.
	settings := s.settings.Current()
	model := s.settings.ModelIn(settings)

	if len(req.Focus) > models.MaxGenerationFocusLength {
		return nil, apperrors.ErrFocusTooLong
	}
	if len(req.Reason) > models.MaxGenerationReasonLength {
		return nil, apperrors.ErrReasonTooLong
	}

	s.deleteExpired()

	scope, err := resolveRatingScope(s.db, userID, req)
	if err != nil {
		return nil, err
	}
	var learned generator.Input
	if user.LearnFromRatings {
		if learned, err = s.learnedFromRatings(userID, scope); err != nil {
			return nil, err
		}
	}

	gen := models.Generation{
		UserID:   userID,
		Provider: s.cfg.Provider,
		Focus:    strings.TrimSpace(req.Focus),
		Reason:   strings.TrimSpace(req.Reason),
		Status:   models.GenerationStatusPending,
	}

	var request *generationRequest
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := lockUser(tx, userID); err != nil {
			return err
		}
		var err error
		if request, err = s.prepare(&gen, req, settings); err != nil {
			return err
		}
		request.model = model
		request.input.Instructions = user.GenerationInstructions
		request.input.UsualDislikes = learned.UsualDislikes
		request.input.LikedElsewhere = learned.LikedElsewhere
		if err := s.fitInput(request, settings.MaxStudyNotesBytes()+promptMargin); err != nil {
			return err
		}

		var pending int64
		if err := tx.Model(&models.Generation{}).
			Where("user_id = ? AND status = ?", userID, models.GenerationStatusPending).
			Count(&pending).Error; err != nil {
			return apperrors.ErrGenerationStoreFailed
		}
		if pending > 0 {
			return apperrors.ErrGenerationAlreadyPending
		}

		if !user.IsAdmin {
			if err := s.checkQuota(tx, userID, gen.QuestionCount, settings.DailyQuestionQuota); err != nil {
				return err
			}
		}

		if err := tx.Create(&gen).Error; err != nil {
			return apperrors.ErrGenerationStoreFailed
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.inFlight.Add(1)
	go s.generate(gen, *request)

	response := s.toResponse(gen)
	return &response, nil
}

// generationUser returns the user when they may generate on this server.
func (s *GenerationService) generationUser(userID uint) (*models.User, error) {
	if !s.cfg.Available() || s.generator == nil {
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

// lockUser makes a user's simultaneous Generation requests run one after the other, so the
// pending and Quota checks hold. A no-op write locks the row on Postgres, and on SQLite takes the
// write lock before anything is read, so a second request waits instead of failing.
func lockUser(tx *gorm.DB, userID uint) error {
	if err := tx.Exec("UPDATE users SET id = id WHERE id = ?", userID).Error; err != nil {
		return apperrors.ErrGenerationStoreFailed
	}
	return nil
}

func (s *GenerationService) checkQuota(tx *gorm.DB, userID uint, requested, quota int) error {
	usage, err := s.quotaUsage(tx, userID, quota)
	if err != nil {
		return err
	}
	if requested > *usage.Remaining {
		return apperrors.NewQuotaExceededError(*usage.Remaining, quota)
	}
	return nil
}

// Quota reports how many questions the user may still generate in the rolling 24-hour window.
func (s *GenerationService) Quota(userID uint) (*models.GenerationQuotaResponse, error) {
	user, err := s.generationUser(userID)
	if err != nil {
		return nil, err
	}
	if user.IsAdmin {
		return &models.GenerationQuotaResponse{Unlimited: true}, nil
	}
	return s.quotaUsage(s.db, userID, s.settings.Current().DailyQuestionQuota)
}

func (s *GenerationService) quotaUsage(tx *gorm.DB, userID uint, quota int) (*models.GenerationQuotaResponse, error) {
	var counted []models.Generation
	if err := tx.Unscoped().Select("question_count", "created_at").
		Where("user_id = ? AND (status <> ? OR counted = ?) AND created_at > ?", userID, models.GenerationStatusFailed, true, time.Now().Add(-quotaWindow)).
		Order("created_at").
		Find(&counted).Error; err != nil {
		return nil, apperrors.ErrGenerationStoreFailed
	}
	used := 0
	for _, g := range counted {
		used += g.QuestionCount
	}
	used = min(used, quota)
	remaining := quota - used
	usage := &models.GenerationQuotaResponse{Limit: &quota, Used: &used, Remaining: &remaining}
	if len(counted) > 0 {
		next := counted[0].CreatedAt.Add(quotaWindow)
		usage.NextAvailableAt = &next
	}
	return usage, nil
}

// fitInput leaves out existing questions to keep the Provider's input under the cap, or refuses when it can't.
func (s *GenerationService) fitInput(request *generationRequest, maxBytes int) error {
	fitted, ok := generator.Fit(request.input, maxBytes)
	if !ok {
		return apperrors.NewValidationError("GENERATION_INPUT_TOO_LARGE",
			fmt.Sprintf("the study notes, focus, generation instructions and question to replace are %d KB, the limit is %d KB",
				(generator.MessageSize(fitted)+1023)/1024, maxBytes/1024))
	}
	request.input = fitted
	return nil
}

func validateCount(count, maxQuestions int) error {
	if count < 1 || count > maxQuestions {
		return apperrors.NewValidationError("INVALID_QUESTION_COUNT",
			fmt.Sprintf("question_count must be between 1 and %d", maxQuestions))
	}
	return nil
}

// prepare checks the request and builds the Provider input; the Study Notes live only in it.
func (s *GenerationService) prepare(gen *models.Generation, req models.CreateGenerationRequest, settings models.ServerSettings) (*generationRequest, error) {
	gen.Kind = req.Kind
	gen.MaxOptions = normalizeMaxOptions(req.MaxOptions)
	input := generator.Input{Focus: gen.Focus, Reason: gen.Reason}
	draft := models.DraftQuizResponse{MaxOptions: gen.MaxOptions}

	switch req.Kind {
	case models.GenerationKindNew:
		gen.QuestionCount = req.QuestionCount
		draft.Title = truncate(strings.TrimSpace(req.Title), models.MaxTitleLength)
		draft.Description = truncate(strings.TrimSpace(req.Description), models.MaxDescriptionLength)
		draft.Type = quizTypeOrPractice(req.Type)
	case models.GenerationKindMore:
		gen.QuestionCount = req.QuestionCount
		if err := addDraftQuestions(&input, req.Questions); err != nil {
			return nil, err
		}
	case models.GenerationKindRegenerate:
		if req.Question == nil {
			return nil, invalidQuestionError("the question to regenerate")
		}
		current, err := questionRequestToSimplified(*req.Question, 0, "the question to regenerate")
		if err != nil {
			return nil, err
		}
		gen.QuestionCount = 1
		input.CurrentQuestion = &current
		if err := addDraftQuestions(&input, req.Questions); err != nil {
			return nil, err
		}
	default:
		return nil, apperrors.ErrInvalidGenerationKind
	}

	notes, stripped, err := studyNotes(req.StudyNotes, settings.MaxStudyNotesBytes())
	if err != nil {
		return nil, err
	}
	input.StudyNotes = notes
	gen.ImagesStripped = stripped
	if err := validateCount(gen.QuestionCount, settings.MaxGenerationQuestions); err != nil {
		return nil, err
	}
	input.Settings = generator.Settings{MaxOptions: gen.MaxOptions, QuestionCount: gen.QuestionCount}

	return &generationRequest{input: input, draft: draft}, nil
}

// studyNotes returns the given notes without images, and whether any were removed.
func studyNotes(given *string, maxBytes int) (string, bool, error) {
	if given == nil {
		return "", false, apperrors.ErrStudyNotesRequired
	}
	notes, stripped := stripImages(*given)
	if strings.TrimSpace(notes) == "" {
		return "", false, apperrors.ErrStudyNotesRequired
	}
	if len(notes) > maxBytes {
		return "", false, apperrors.NewValidationError("STUDY_NOTES_TOO_LARGE",
			fmt.Sprintf("study notes are %d KB, the limit is %d KB", (len(notes)+1023)/1024, maxBytes/1024))
	}
	return notes, stripped, nil
}

// addDraftQuestions sends the Draft's questions rated up as liked examples, those rated down with
// their problems, and the rest as questions to avoid.
func addDraftQuestions(input *generator.Input, questions []models.QuestionRequest) error {
	if len(questions) > models.MaxQuestionsPerQuiz {
		return apperrors.NewValidationError("TOO_MANY_QUESTIONS",
			fmt.Sprintf("the draft has %d questions, maximum is %d", len(questions), models.MaxQuestionsPerQuiz))
	}
	for i, q := range questions {
		simple, err := questionRequestToSimplified(q, i, fmt.Sprintf("question %d", i+1))
		if err != nil {
			return err
		}
		switch {
		case q.Rating != nil && *q.Rating == models.RatingUp:
			input.LikedQuestions = append(input.LikedQuestions, simple)
		case q.Rating != nil && *q.Rating == models.RatingDown:
			disliked, err := dislikedQuestion(simple, q)
			if err != nil {
				return err
			}
			input.DislikedQuestions = append(input.DislikedQuestions, disliked)
		default:
			input.ExistingQuestions = append(input.ExistingQuestions, simple)
		}
	}
	return nil
}

func dislikedQuestion(simple models.SimplifiedQuestion, q models.QuestionRequest) (generator.DislikedQuestion, error) {
	rating, err := normalizeRating(q.Rating, q.RatingReasons, q.RatingNote)
	if err != nil {
		return generator.DislikedQuestion{}, err
	}
	disliked := generator.DislikedQuestion{SimplifiedQuestion: simple}
	for _, code := range parseReasonCodes(rating.reasons) {
		disliked.Problems = append(disliked.Problems, models.RatingReasonLabel(code))
	}
	if rating.note != nil {
		disliked.Note = *rating.note
	}
	return disliked, nil
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}

func quizTypeOrPractice(t string) string {
	if t == models.QuizTypeExam {
		return t
	}
	return models.QuizTypePractice
}

func invalidQuestionError(name string) error {
	return apperrors.NewValidationError("INVALID_QUESTION",
		fmt.Sprintf("%s needs text and %d to %d options", name, models.MinOptionsLimit, models.MaxOptionsLimit))
}

func questionRequestToSimplified(q models.QuestionRequest, index int, name string) (models.SimplifiedQuestion, error) {
	if strings.TrimSpace(q.Question) == "" || len(q.Options) < models.MinOptionsLimit || len(q.Options) > models.MaxOptionsLimit {
		return models.SimplifiedQuestion{}, invalidQuestionError(name)
	}
	if err := checkVarietyLimits(q, index); err != nil {
		return models.SimplifiedQuestion{}, err
	}
	return models.SimplifiedQuestion{
		Question:             q.Question,
		QuestionType:         q.QuestionType,
		AlternativeQuestions: q.AlternativeQuestions,
		Options:              q.Options,
		ExtraWrongAnswers:    q.ExtraWrongAnswers,
		Answer:               oneBasedAnswers(q.CorrectAnswers),
		OptionWordings:       q.OptionWordings,
		Explanation:          q.Explanation,
		Code:                 q.Code,
		Language:             q.Language,
	}, nil
}

func oneBasedAnswers(answers []int) []string {
	out := make([]string, 0, len(answers))
	for _, a := range answers {
		out = append(out, fmt.Sprint(a+1))
	}
	return out
}

func (s *GenerationService) generate(gen models.Generation, request generationRequest) {
	defer s.inFlight.Done()
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("Generation panicked", zap.Uint("generation_id", gen.ID), zap.Any("panic", r))
			s.finish(gen.ID, failedUpdate(errGenerationProvider))
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), generationTimeout)
	defer cancel()

	generated, err := s.generator.Generate(ctx, request.model, request.input)
	if err != nil {
		s.log.Error("Generation failed", zap.Uint("generation_id", gen.ID), zap.Error(err))
		update := failedUpdate(errGenerationProvider)
		var replied *generator.ReplyError
		if errors.As(err, &replied) {
			update["counted"] = true
			addUsage(update, replied.Usage)
		}
		s.finish(gen.ID, update)
		return
	}

	questions, dropped := s.convertGenerated(generated.Questions, gen.MaxOptions)
	if len(questions) > gen.QuestionCount {
		questions = questions[:gen.QuestionCount]
	}
	if len(questions) == 0 {
		update := failedUpdate(errGenerationNoValid)
		update["dropped_count"] = dropped
		update["model"] = generated.Model
		update["counted"] = true
		addUsage(update, generated.Usage)
		s.finish(gen.ID, update)
		return
	}

	draft := request.draft
	draft.Questions = s.quizService.toDraft(models.Quiz{MaxOptions: gen.MaxOptions, Questions: questions}).Questions
	draftJSON, err := json.Marshal(draft)
	if err != nil {
		s.finish(gen.ID, failedUpdate(errGenerationProvider))
		return
	}

	update := map[string]any{
		statusColumn:    models.GenerationStatusCompleted,
		"draft":         string(draftJSON),
		"dropped_count": dropped,
		"model":         generated.Model,
	}
	addUsage(update, generated.Usage)
	s.finish(gen.ID, update)
}

func addUsage(update map[string]any, usage generator.Usage) {
	update["input_tokens"] = usage.InputTokens
	update["output_tokens"] = usage.OutputTokens
}

// convertGenerated passes LLM output through the import converter and validation, dropping invalid questions.
func (s *GenerationService) convertGenerated(generated []models.SimplifiedQuestion, maxOptions int) ([]models.Question, int) {
	parser := NewJSONParser()
	questions := make([]models.Question, 0, len(generated))
	dropped := 0
	for i := range generated {
		req, err := parser.convertQuestion(&generated[i])
		if err != nil {
			dropped++
			continue
		}
		vq, err := validateAndPrepareQuestion(*req, i, maxOptions)
		if err != nil {
			dropped++
			continue
		}
		questions = append(questions, vq.toQuestion(0))
	}
	return questions, dropped
}

// finish writes the outcome only while the Generation is still pending, so a
// Generation already marked interrupted is never overwritten.
func (s *GenerationService) finish(id uint, updates map[string]any) {
	if err := s.db.Model(&models.Generation{}).
		Where("id = ? AND status = ?", id, models.GenerationStatusPending).
		Updates(updates).Error; err != nil {
		s.log.Error("Failed to store generation result", zap.Uint("generation_id", id), zap.Error(err))
	}
}

func (s *GenerationService) owned(userID, id uint) (*models.Generation, error) {
	var gen models.Generation
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&gen).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrGenerationNotFound
		}
		return nil, apperrors.ErrGenerationStoreFailed
	}
	return &gen, nil
}

func (s *GenerationService) Get(userID, id uint) (*models.GenerationResponse, error) {
	gen, err := s.owned(userID, id)
	if err != nil {
		return nil, err
	}
	response := s.toResponse(*gen)
	return &response, nil
}

// List returns the caller's Generations, most recent first, without their Drafts.
func (s *GenerationService) List(userID uint, filter models.GenerationFilter) ([]models.GenerationResponse, error) {
	query := s.db.Omit("draft").Where("user_id = ?", userID)
	if filter.Kind != "" {
		query = query.Where("kind = ?", filter.Kind)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Saved != nil {
		query = query.Where("saved = ?", *filter.Saved)
	}
	var gens []models.Generation
	if err := query.Order("created_at DESC, id DESC").Find(&gens).Error; err != nil {
		return nil, apperrors.ErrGenerationStoreFailed
	}
	result := make([]models.GenerationResponse, 0, len(gens))
	for _, g := range gens {
		result = append(result, s.toResponse(g))
	}
	return result, nil
}

// Delete discards a finished Generation: its Draft is cleared, and it keeps counting against the quota.
func (s *GenerationService) Delete(userID, id uint) error {
	gen, err := s.owned(userID, id)
	if err != nil {
		return err
	}
	if gen.Status == models.GenerationStatusPending {
		return apperrors.ErrGenerationPending
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(gen).Update("draft", "").Error; err != nil {
			return apperrors.ErrGenerationStoreFailed
		}
		if err := tx.Delete(gen).Error; err != nil {
			return apperrors.ErrGenerationStoreFailed
		}
		return nil
	})
}

func (s *GenerationService) toResponse(g models.Generation) models.GenerationResponse {
	response := models.GenerationResponse{
		ID:             g.ID,
		Kind:           g.Kind,
		Status:         g.Status,
		Error:          g.Error,
		QuestionCount:  g.QuestionCount,
		DroppedCount:   g.DroppedCount,
		ImagesStripped: g.ImagesStripped,
		Saved:          g.Saved,
		CreatedAt:      g.CreatedAt,
	}
	if g.Draft != "" {
		var draft models.DraftQuizResponse
		if err := json.Unmarshal([]byte(g.Draft), &draft); err != nil {
			s.log.Warn("Failed to parse stored draft", zap.Uint("generation_id", g.ID), zap.Error(err))
		} else {
			response.Draft = &draft
		}
	}
	return response
}
