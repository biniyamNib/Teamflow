package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"
)

type WorkspaceHandler struct {
	service *services.AuthService
}

type updateWorkspaceRequest struct {
    Name        string `json:"name" binding:"required"`
    Description string `json:"description"`
}

func NewWorkspaceHandler(service *services.AuthService) *WorkspaceHandler {
	return &WorkspaceHandler{service: service}
}

type createWorkspaceRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (h *WorkspaceHandler) List(c *gin.Context) {
	workspaces, err := h.service.ListWorkspaces(c.Request.Context(), middleware.CurrentUserID(c))
	if err != nil {
		internalError(c)
		return
	}
	success(c, http.StatusOK, "Workspaces retrieved", gin.H{"workspaces": workspaces})
}

func (h *WorkspaceHandler) Create(c *gin.Context) {
    var req createWorkspaceRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        failure(c, http.StatusBadRequest, "Workspace name is required")
        return
    }

    workspace, err := h.service.CreateWorkspace(
        c.Request.Context(),
        middleware.CurrentUserID(c),
        req.Name,
        req.Description,
    )

    if err != nil {
        if errors.Is(err, services.ErrInvalidInput) {
            failure(
                c,
                http.StatusBadRequest,
                "Workspace name must be 2–100 characters and description must be at most 500 characters",
            )
            return
        }

        if errors.Is(err, services.ErrWorkspaceNameTaken) {
            failure(
                c,
                http.StatusConflict,
                "A workspace with this name already exists",
            )
            return
        }

        internalError(c)
        return
    }

    success(c, http.StatusCreated, "Workspace created", gin.H{
        "workspace": workspace,
    })
}

func (h *WorkspaceHandler) Get(c *gin.Context) {
	workspace, err := h.service.GetWorkspace(c.Request.Context(), c.Param("workspaceID"), middleware.CurrentUserID(c))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			// Do not reveal whether a workspace exists for a non-member.
			failure(c, http.StatusNotFound, "Workspace not found")
			return
		}
		internalError(c)
		return
	}
	success(c, http.StatusOK, "Workspace retrieved", gin.H{"workspace": workspace})
}

func (h *WorkspaceHandler) Update(c *gin.Context) {
    var req updateWorkspaceRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        failure(c, http.StatusBadRequest, "Workspace name is required")
        return
    }

    workspace, err := h.service.UpdateWorkspace(
        c.Request.Context(),
        c.Param("workspaceID"),
        middleware.CurrentUserID(c),
        req.Name,
        req.Description,
    )

    if err != nil {
        if errors.Is(err, repositories.ErrNotFound) {
            failure(c, http.StatusNotFound, "Workspace not found")
            return
        }

        if errors.Is(err, services.ErrInvalidInput) {
            failure(
                c,
                http.StatusBadRequest,
                "Workspace name must be 2–100 characters and description must be at most 500 characters",
            )
            return
        }

        if errors.Is(err, services.ErrWorkspaceNameTaken) {
            failure(
                c,
                http.StatusConflict,
                "A workspace with this name already exists",
            )
            return
        }

        internalError(c)
        return
    }

    success(c, http.StatusOK, "Workspace updated", gin.H{
        "workspace": workspace,
    })
}

func (h *WorkspaceHandler) Delete(c *gin.Context) {
    err := h.service.DeleteWorkspace(
        c.Request.Context(),
        c.Param("workspaceID"),
        middleware.CurrentUserID(c),
    )

    if err != nil {
        if errors.Is(err, repositories.ErrNotFound) {
            failure(c, http.StatusNotFound, "Workspace not found")
            return
        }

        internalError(c)
        return
    }

    success(c, http.StatusOK, "Workspace deleted", nil)
}