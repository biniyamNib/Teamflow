package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
	service *services.ActivityService
}

func NewActivityHandler(service *services.ActivityService) *ActivityHandler {
	return &ActivityHandler{service: service}
}

func (h *ActivityHandler) List(c *gin.Context) {
	limit := 20

	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			failure(c, http.StatusBadRequest, "Invalid activity limit")
			return
		}

		limit = parsed
	}

	activities, err := h.service.List(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		c.Param("workspaceID"),
		limit,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrActivityInvalidInput):
			failure(c, http.StatusBadRequest, "Invalid activity request")

		case errors.Is(err, repositories.ErrNotFound):
			failure(c, http.StatusNotFound, "Workspace not found")

		default:
			internalError(c)
		}
		return
	}

	success(c, http.StatusOK, "Activities retrieved", gin.H{
		"activities": activities,
	})
}
