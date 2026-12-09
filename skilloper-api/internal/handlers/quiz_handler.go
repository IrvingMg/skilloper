package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/middleware"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

const (
	ViewModeEdit = "edit"
)

func isAllowedImportMimeType(mimeType string) bool {
	allowedTypes := []string{
		"text/plain", // Some systems send JSON as text/plain
		"application/json",
		"application/octet-stream", // Fallback for unknown types
	}
	for _, allowed := range allowedTypes {
		if strings.HasPrefix(mimeType, allowed) {
			return true
		}
	}
	return false
}

type QuizHandler struct {
	service *services.QuizService
	log     *zap.Logger
	errH    *ErrorHandler
}

func NewQuizHandler(service *services.QuizService, errH *ErrorHandler, log *zap.Logger) *QuizHandler {
	return &QuizHandler{
		service: service,
		log:     log,
		errH:    errH,
	}
}

// GetQuizSummaries handles GET /quizzes/summaries
func (h *QuizHandler) GetQuizSummaries(c *gin.Context) {
	h.log.Debug("Fetching quiz summaries")

	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	var params models.PaginationParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidPaginationParams, "parse_pagination_params")
		return
	}
	if !params.Validate() {
		h.errH.Handle(c, apperrors.ErrInvalidPaginationParams, "validate_pagination_params")
		return
	}

	h.log.Debug("Pagination params",
		zap.Int("limit", params.Limit),
		zap.Int("offset", params.Offset),
		zap.String("search", params.Search),
		zap.String("type", params.Type))

	result, err := h.service.GetPaginatedSummaries(params, userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "fetch_quiz_summaries")
		return
	}

	h.log.Debug("Successfully fetched quiz summaries",
		zap.Int("count", len(result.Data)),
		zap.Int("total", result.Pagination.TotalCount))
	c.JSON(http.StatusOK, result)
}

// GetQuiz handles GET /quizzes/:id
func (h *QuizHandler) GetQuiz(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidQuizID, "parse_quiz_id")
		return
	}

	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)
	includeAnswers := c.Query("view") == ViewModeEdit

	if includeAnswers {
		h.log.Debug("Fetching quiz with answers for edit mode", zap.Int("id", id))

		quiz, err := h.service.GetByIDWithAnswers(uint(id), userID, isAdmin)
		if err != nil {
			h.errH.Handle(c, err, "fetch_quiz")
			return
		}

		h.log.Debug("Successfully fetched quiz with answers",
			zap.Int("id", id),
			zap.String("title", quiz.Title))
		c.JSON(http.StatusOK, quiz)
		return
	}

	h.log.Debug("Fetching quiz with dynamic shuffling", zap.Int("id", id))

	quiz, err := h.service.GetByID(uint(id), userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "fetch_quiz")
		return
	}

	h.log.Debug("Successfully fetched quiz with shuffling",
		zap.Int("id", id),
		zap.String("title", quiz.Title))
	c.JSON(http.StatusOK, quiz)
}

// CreateQuiz handles POST /quizzes
func (h *QuizHandler) CreateQuiz(c *gin.Context) {
	userID := middleware.GetUserID(c)
	contentType := c.ContentType()

	dryRun := c.Query("dry_run") == "true"

	if contentType == "multipart/form-data" || c.Request.MultipartForm != nil {
		h.handleImport(c, userID, dryRun)
		return
	}

	h.log.Debug("Creating new quiz")

	var req models.CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_create_request")
		return
	}

	if dryRun {
		h.respondDryRun(c, req)
		return
	}

	h.log.Debug("Creating quiz", zap.String("title", req.Title), zap.String("type", req.Type))

	quiz, err := h.service.Create(req, userID)
	if err != nil {
		h.errH.Handle(c, err, "create_quiz")
		return
	}

	h.log.Debug("Successfully created quiz", zap.Uint("id", quiz.ID), zap.String("title", quiz.Title))
	c.JSON(http.StatusCreated, quiz)
}

// UpdateQuiz handles PUT /quizzes/:id
func (h *QuizHandler) UpdateQuiz(c *gin.Context) {
	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidQuizID, "parse_quiz_id")
		return
	}

	h.log.Debug("Updating quiz", zap.Int("id", id))

	var req models.CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_update_request")
		return
	}

	quiz, err := h.service.Update(uint(id), req, userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "update_quiz")
		return
	}

	h.log.Debug("Successfully updated quiz", zap.Int("id", id), zap.String("title", quiz.Title))
	c.JSON(http.StatusOK, quiz)
}

// DeleteQuiz handles DELETE /quizzes/:id
func (h *QuizHandler) DeleteQuiz(c *gin.Context) {
	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidQuizID, "parse_quiz_id")
		return
	}

	h.log.Debug("Deleting quiz", zap.Int("id", id))

	err = h.service.Delete(uint(id), userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "delete_quiz")
		return
	}

	h.log.Debug("Successfully deleted quiz", zap.Int("id", id))
	c.Status(http.StatusNoContent)
}

// UpdateQuizCollection handles PATCH /quizzes/:id/collection
func (h *QuizHandler) UpdateQuizCollection(c *gin.Context) {
	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidQuizID, "parse_quiz_id")
		return
	}

	h.log.Debug("Updating quiz collection", zap.Int("id", id))

	var req models.UpdateQuizCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_update_collection_request")
		return
	}

	err = h.service.SetCollection(uint(id), req.CollectionID, userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "update_quiz_collection")
		return
	}

	h.log.Debug("Successfully updated quiz collection", zap.Int("id", id))
	c.Status(http.StatusNoContent)
}

// BulkUpdateQuizCollection handles POST /quizzes/bulk-collection
func (h *QuizHandler) BulkUpdateQuizCollection(c *gin.Context) {
	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	h.log.Debug("Bulk updating quiz collections")

	var req models.BulkUpdateQuizCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_bulk_collection_request")
		return
	}

	err := h.service.BulkSetCollection(req.QuizIDs, req.CollectionID, userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "bulk_update_quiz_collection")
		return
	}

	h.log.Debug("Successfully bulk updated quiz collections", zap.Int("requested_count", len(req.QuizIDs)))
	c.Status(http.StatusNoContent)
}

// BulkDeleteQuizzes handles POST /quizzes/bulk-delete
func (h *QuizHandler) BulkDeleteQuizzes(c *gin.Context) {
	userID := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	h.log.Debug("Bulk deleting quizzes")

	var req models.BulkDeleteQuizzesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_bulk_delete_request")
		return
	}

	err := h.service.BulkDelete(req.QuizIDs, userID, isAdmin)
	if err != nil {
		h.errH.Handle(c, err, "bulk_delete_quizzes")
		return
	}

	h.log.Debug("Successfully bulk deleted quizzes", zap.Int("requested_count", len(req.QuizIDs)))
	c.Status(http.StatusNoContent)
}

func (h *QuizHandler) handleImport(c *gin.Context, userID uint, dryRun bool) {
	h.log.Debug("Importing quiz from file")

	file, err := c.FormFile("file")
	if err != nil {
		h.errH.Handle(c, apperrors.ErrFileRequired, "parse_import_file")
		return
	}

	if file.Size > models.MaxImportFileSize {
		h.errH.Handle(c, apperrors.ErrFileTooLarge, "validate_file_size")
		return
	}

	mimeType := file.Header.Get("Content-Type")
	if !isAllowedImportMimeType(mimeType) {
		h.errH.Handle(c, apperrors.NewValidationError("INVALID_FILE_TYPE",
			"only JSON files are allowed"), "validate_file_type")
		return
	}

	h.log.Debug("Processing uploaded file", zap.String("filename", file.Filename), zap.Int64("size", file.Size))

	if dryRun {
		req, err := h.service.ParseImportFile(file)
		if err != nil {
			h.errH.Handle(c, err, "parse_import_file")
			return
		}
		h.respondDryRun(c, *req)
		return
	}

	quiz, err := h.service.ImportFromFile(file, userID)
	if err != nil {
		h.errH.Handle(c, err, "import_quiz")
		return
	}

	h.log.Debug("Successfully imported quiz",
		zap.String("filename", file.Filename),
		zap.String("title", quiz.Title),
		zap.Int("questions", quiz.QuestionCount))

	c.JSON(http.StatusCreated, quiz)
}

func (h *QuizHandler) respondDryRun(c *gin.Context, req models.CreateQuizRequest) {
	draft, err := h.service.DryRun(req)
	if err != nil {
		h.errH.Handle(c, err, "dry_run_quiz")
		return
	}
	c.JSON(http.StatusOK, draft)
}

func parseQuizAndQuestionIDs(c *gin.Context) (uint, uint, error) {
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil || quizID <= 0 {
		return 0, 0, apperrors.ErrInvalidQuizID
	}
	questionID, err := strconv.Atoi(c.Param("qid"))
	if err != nil || questionID <= 0 {
		return 0, 0, apperrors.ErrInvalidQuestionID
	}
	return uint(quizID), uint(questionID), nil
}

// SetRating handles PUT /quizzes/:id/questions/:qid/rating
func (h *QuizHandler) SetRating(c *gin.Context) {
	quizID, questionID, err := parseQuizAndQuestionIDs(c)
	if err != nil {
		h.errH.Handle(c, err, "parse_rating_ids")
		return
	}

	var req models.SetRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_rating_request")
		return
	}

	rating, err := h.service.SetRating(quizID, questionID, middleware.GetUserID(c), req)
	if err != nil {
		h.errH.Handle(c, err, "set_rating")
		return
	}
	c.JSON(http.StatusOK, rating)
}

// ClearRating handles DELETE /quizzes/:id/questions/:qid/rating
func (h *QuizHandler) ClearRating(c *gin.Context) {
	quizID, questionID, err := parseQuizAndQuestionIDs(c)
	if err != nil {
		h.errH.Handle(c, err, "parse_rating_ids")
		return
	}

	if err := h.service.ClearRating(quizID, questionID, middleware.GetUserID(c)); err != nil {
		h.errH.Handle(c, err, "clear_rating")
		return
	}
	c.Status(http.StatusNoContent)
}
