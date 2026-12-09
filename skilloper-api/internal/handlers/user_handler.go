package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

// UserHandler serves the admin-only user management endpoints.
type UserHandler struct {
	service *services.UserService
	errH    *ErrorHandler
}

func NewUserHandler(service *services.UserService, errH *ErrorHandler) *UserHandler {
	return &UserHandler{service: service, errH: errH}
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.service.List()
	if err != nil {
		h.errH.Handle(c, err, "list_users")
		return
	}
	c.JSON(http.StatusOK, users)
}

// UpdateUser handles PATCH /users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		h.errH.Handle(c, apperrors.ErrInvalidUserID, "parse_user_id")
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_update_user_request")
		return
	}

	user, err := h.service.Update(uint(id), req)
	if err != nil {
		h.errH.Handle(c, err, "update_user")
		return
	}
	c.JSON(http.StatusOK, user)
}
