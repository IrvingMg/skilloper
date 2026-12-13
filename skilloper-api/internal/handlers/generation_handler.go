package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/middleware"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

type GenerationHandler struct {
	service *services.GenerationService
	errH    *ErrorHandler
}

func NewGenerationHandler(service *services.GenerationService, errH *ErrorHandler) *GenerationHandler {
	return &GenerationHandler{service: service, errH: errH}
}

// CreateGeneration handles POST /generations
func (h *GenerationHandler) CreateGeneration(c *gin.Context) {
	var req models.CreateGenerationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_generation_request")
		return
	}

	gen, err := h.service.Create(middleware.GetUserID(c), req)
	if err != nil {
		h.errH.Handle(c, err, "create_generation")
		return
	}
	c.JSON(http.StatusAccepted, gen)
}

// GetPreferences handles GET /users/me/generation-preferences
func (h *GenerationHandler) GetPreferences(c *gin.Context) {
	prefs, err := h.service.Preferences(middleware.GetUserID(c))
	if err != nil {
		h.errH.Handle(c, err, "get_generation_preferences")
		return
	}
	c.JSON(http.StatusOK, prefs)
}

// UpdatePreferences handles PUT /users/me/generation-preferences
func (h *GenerationHandler) UpdatePreferences(c *gin.Context) {
	var req models.GenerationPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_generation_preferences")
		return
	}
	prefs, err := h.service.UpdatePreferences(middleware.GetUserID(c), req)
	if err != nil {
		h.errH.Handle(c, err, "update_generation_preferences")
		return
	}
	c.JSON(http.StatusOK, prefs)
}

// ClearFeedbackLog handles DELETE /users/me/feedback-log
func (h *GenerationHandler) ClearFeedbackLog(c *gin.Context) {
	if err := h.service.ClearFeedbackLog(middleware.GetUserID(c)); err != nil {
		h.errH.Handle(c, err, "clear_feedback_log")
		return
	}
	c.Status(http.StatusNoContent)
}

// GetGeneration handles GET /generations/:id
func (h *GenerationHandler) GetGeneration(c *gin.Context) {
	id, ok := h.parseID(c)
	if !ok {
		return
	}
	gen, err := h.service.Get(middleware.GetUserID(c), id)
	if err != nil {
		h.errH.Handle(c, err, "get_generation")
		return
	}
	c.JSON(http.StatusOK, gen)
}

// ListGenerations handles GET /generations
func (h *GenerationHandler) ListGenerations(c *gin.Context) {
	var filter models.GenerationFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidGenerationFilter, "parse_generation_filter")
		return
	}
	gens, err := h.service.List(middleware.GetUserID(c), filter)
	if err != nil {
		h.errH.Handle(c, err, "list_generations")
		return
	}
	c.JSON(http.StatusOK, gens)
}

// GetQuota handles GET /generations/quota
func (h *GenerationHandler) GetQuota(c *gin.Context) {
	quota, err := h.service.Quota(middleware.GetUserID(c))
	if err != nil {
		h.errH.Handle(c, err, "get_generation_quota")
		return
	}
	c.JSON(http.StatusOK, quota)
}

// DeleteGeneration handles DELETE /generations/:id
func (h *GenerationHandler) DeleteGeneration(c *gin.Context) {
	id, ok := h.parseID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(middleware.GetUserID(c), id); err != nil {
		h.errH.Handle(c, err, "delete_generation")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *GenerationHandler) parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		h.errH.Handle(c, apperrors.ErrInvalidGenerationID, "parse_generation_id")
		return 0, false
	}
	return uint(id), true
}
