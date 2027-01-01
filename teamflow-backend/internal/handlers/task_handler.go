package handlers

import (
	"errors"
	"net/http"

	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *services.TaskService
}

func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

type taskRequest struct {
	ProjectID   *string `json:"projectId"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	AssigneeID  *string `json:"assigneeId"`
	DueDate     *string `json:"dueDate"`
}

func (h *TaskHandler) List(c *gin.Context) {
	tasks, err := h.service.List(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		services.TaskFilters{
			ProjectID:  c.Query("projectId"),
			Status:     c.Query("status"),
			AssigneeID: c.Query("assigneeId"),
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Tasks retrieved", gin.H{
		"tasks": tasks,
	})
}

func (h *TaskHandler) Get(c *gin.Context) {
	task, err := h.service.Get(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("taskID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Task retrieved", gin.H{
		"task": task,
	})
}

func (h *TaskHandler) Create(c *gin.Context) {
	var request taskRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.service.Create(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		services.TaskInput{
			ProjectID:   request.ProjectID,
			Title:       request.Title,
			Description: request.Description,
			Status:      request.Status,
			Priority:    request.Priority,
			AssigneeID:  request.AssigneeID,
			DueDate:     request.DueDate,
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusCreated, "Task created", gin.H{
		"task": task,
	})
}

func (h *TaskHandler) Update(c *gin.Context) {
	var request taskRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		failure(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.service.Update(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("taskID"),
		services.TaskInput{
			ProjectID:   request.ProjectID,
			Title:       request.Title,
			Description: request.Description,
			Status:      request.Status,
			Priority:    request.Priority,
			AssigneeID:  request.AssigneeID,
			DueDate:     request.DueDate,
		},
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Task updated", gin.H{
		"task": task,
	})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	err := h.service.Delete(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		c.Param("taskID"),
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	success(c, http.StatusOK, "Task deleted", nil)
}

func (h *TaskHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrTaskInvalidInput):
		failure(c, http.StatusBadRequest, "Invalid task input")

	case errors.Is(err, services.ErrTaskForbidden):
		failure(c, http.StatusForbidden, "You do not have permission to delete this task")

	case errors.Is(err, repositories.ErrNotFound):
		failure(c, http.StatusNotFound, "Task or workspace not found")

	default:
		internalError(c)
	}
}
