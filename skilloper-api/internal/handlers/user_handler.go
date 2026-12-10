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

// UserHandler serves the admin-only user and Invite management endpoints.
type UserHandler struct {
	service *services.UserService
	invites *services.InviteService
	errH    *ErrorHandler
}

func NewUserHandler(service *services.UserService, invites *services.InviteService, errH *ErrorHandler) *UserHandler {
	return &UserHandler{service: service, invites: invites, errH: errH}
}

// CreateInvite handles POST /invites
func (h *UserHandler) CreateInvite(c *gin.Context) {
	var req models.CreateInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errH.Handle(c, apperrors.ErrInvalidJSONFormat, "parse_create_invite_request")
		return
	}
	invite, err := h.invites.Create(middleware.GetUserID(c), req)
	if err != nil {
		h.errH.Handle(c, err, "create_invite")
		return
	}
	c.JSON(http.StatusCreated, invite)
}

// ListInvites handles GET /invites, listing the pending ones.
func (h *UserHandler) ListInvites(c *gin.Context) {
	invites, err := h.invites.ListPending()
	if err != nil {
		h.errH.Handle(c, err, "list_invites")
		return
	}
	c.JSON(http.StatusOK, invites)
}

// RevokeInvite handles POST /invites/:id/revocation
func (h *UserHandler) RevokeInvite(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		h.errH.Handle(c, apperrors.ErrInvalidInviteID, "parse_invite_id")
		return
	}
	if err := h.invites.Revoke(uint(id)); err != nil {
		h.errH.Handle(c, err, "revoke_invite")
		return
	}
	c.Status(http.StatusNoContent)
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
