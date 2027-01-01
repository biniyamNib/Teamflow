package handlers

import (
	"errors"
	"net/http"

	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	service *services.ProjectService
}

func NewProjectHandler(service *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

type projectRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	StartDate   *string `json:"startDate"`
	DueDate     *string `json:"dueDate"`
}

func (h *ProjectHandler) List(c *gin.Context) {
	projects, err := h.service.List(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Projects retrieved", gin.H{
		"projects": projects,
	})
}

func (h *ProjectHandler) Get(c *gin.Context) {
	project, err := h.service.Get(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("projectID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Project retrieved", gin.H{
		"project": project,
	})
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var request projectRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	project, err := h.service.Create(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		services.ProjectInput{
			Name:        request.Name,
			Description: request.Description,
			Status:      request.Status,
			StartDate:   request.StartDate,
			DueDate:     request.DueDate,
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusCreated, "Project created", gin.H{
		"project": project,
	})
}

func (h *ProjectHandler) Update(c *gin.Context) {
	var request projectRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	project, err := h.service.Update(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("projectID"),
		services.ProjectInput{
			Name:        request.Name,
			Description: request.Description,
			Status:      request.Status,
			StartDate:   request.StartDate,
			DueDate:     request.DueDate,
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Project updated", gin.H{
		"project": project,
	})
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	err := h.service.Delete(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("projectID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Project deleted", nil)
}

func (h *ProjectHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrProjectInvalidInput):
		failure(c, http.StatusBadRequest, "Invalid project input")

	case errors.Is(err, services.ErrProjectForbidden):
		failure(c, http.StatusForbidden, "You do not have permission to manage projects")

	case errors.Is(err, repositories.ErrNotFound):
		failure(c, http.StatusNotFound, "Project or workspace not found")

	default:
		internalError(c)
	}
}
