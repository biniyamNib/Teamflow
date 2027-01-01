package handlers

import (
	"errors"
	"net/http"

	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type WorkspaceMemberHandler struct {
	service *services.WorkspaceMemberService
}

func NewWorkspaceMemberHandler(
	service *services.WorkspaceMemberService,
) *WorkspaceMemberHandler {
	return &WorkspaceMemberHandler{service: service}
}

type addMemberRequest struct {
	Email string `json:"email" binding:"required"`
	Role  string `json:"role"`
}

type updateMemberRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

func (h *WorkspaceMemberHandler) List(c *gin.Context) {
	members, err := h.service.List(
		c.Request.Context(),
		c.Param("workspaceID"),
		middleware.CurrentUserID(c),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Workspace members retrieved", gin.H{
		"members": members,
	})
}

func (h *WorkspaceMemberHandler) Add(c *gin.Context) {
	var request addMemberRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	member, err := h.service.Add(
		c.Request.Context(),
		c.Param("workspaceID"),
		middleware.CurrentUserID(c),
		services.AddMemberInput{
			Email: request.Email,
			Role:  request.Role,
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusCreated, "Workspace member added", gin.H{
		"member": member,
	})
}

func (h *WorkspaceMemberHandler) UpdateRole(c *gin.Context) {
	var request updateMemberRoleRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	member, err := h.service.UpdateRole(
		c.Request.Context(),
		c.Param("workspaceID"),
		middleware.CurrentUserID(c),
		c.Param("userID"),
		request.Role,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Member role updated", gin.H{
		"member": member,
	})
}

func (h *WorkspaceMemberHandler) Remove(c *gin.Context) {
	err := h.service.Remove(
		c.Request.Context(),
		c.Param("workspaceID"),
		middleware.CurrentUserID(c),
		c.Param("userID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Workspace member removed", nil)
}

func (h *WorkspaceMemberHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrMemberInvalidInput):
		failure(c, http.StatusBadRequest, "Invalid member input")

	case errors.Is(err, services.ErrMemberForbidden):
		failure(c, http.StatusForbidden, "You do not have permission to perform this action")

	case errors.Is(err, repositories.ErrAlreadyMember):
		failure(c, http.StatusConflict, "User is already a workspace member")

	case errors.Is(err, repositories.ErrMemberUserNotFound):
		failure(c, http.StatusNotFound, "Registered user not found")

	case errors.Is(err, repositories.ErrNotFound):
		failure(c, http.StatusNotFound, "Workspace or member not found")

	default:
		internalError(c)
	}
}
