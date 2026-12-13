package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/middleware"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

// SettingsHandler serves the Admin-only Server settings.
type SettingsHandler struct {
	service *services.SettingsService
	errH    *ErrorHandler
}

func NewSettingsHandler(service *services.SettingsService, errH *ErrorHandler) *SettingsHandler {
	return &SettingsHandler{service: service, errH: errH}
}

// GetSettings handles GET /settings
func (h *SettingsHandler) GetSettings(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.Response())
}

// UpdateSettings handles PATCH /settings
func (h *SettingsHandler) UpdateSettings(c *gin.Context) {
	var req models.UpdateServerSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_update_settings_request")
		return
	}
	settings, err := h.service.Update(c.Request.Context(), middleware.GetUsername(c), req)
	if err != nil {
		h.errH.Handle(c, err, "update_settings")
		return
	}
	c.JSON(http.StatusOK, settings)
}
