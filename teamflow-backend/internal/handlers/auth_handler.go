package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"teamflow-backend/internal/config"
	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"
)

type AuthHandler struct {
	service *services.AuthService
	cfg     config.Config
}

func NewAuthHandler(service *services.AuthService, cfg config.Config) *AuthHandler {
	return &AuthHandler{service: service, cfg: cfg}
}

type registerRequest struct {
	Name          string `json:"name" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required"`
	WorkspaceName string `json:"workspaceName" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failure(c, http.StatusBadRequest, "Please provide a valid name, email, password, and workspace name")
		return
	}

	result, err := h.service.Register(c.Request.Context(), req.Name, req.Email, req.Password, req.WorkspaceName)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			failure(c, http.StatusBadRequest, "Name and workspace name must be 2-100 characters; password must be 8-72 characters")
		case errors.Is(err, services.ErrEmailTaken):
			failure(c, http.StatusConflict, "An account with this email already exists")
		default:
			internalError(c)
		}
		return
	}

	h.setRefreshCookie(c, result.RefreshToken, result.RefreshExpiresAt)
	success(c, http.StatusCreated, "Account created successfully", gin.H{
		"user": result.User, "workspace": result.Workspace, "accessToken": result.AccessToken,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failure(c, http.StatusBadRequest, "Please provide a valid email and password")
		return
	}
	result, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			failure(c, http.StatusBadRequest, "Email and password are required")
		case errors.Is(err, services.ErrInvalidCredentials):
			failure(c, http.StatusUnauthorized, "Invalid email or password")
		default:
			internalError(c)
		}
		return
	}
	h.setRefreshCookie(c, result.RefreshToken, result.RefreshExpiresAt)
	success(c, http.StatusOK, "Login successful", gin.H{
		"user": result.User, "accessToken": result.AccessToken,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	cookie, err := c.Cookie("teamflow_refresh")
	if err != nil {
		failure(c, http.StatusUnauthorized, "Refresh token is missing")
		return
	}
	result, err := h.service.Refresh(c.Request.Context(), cookie)
	if err != nil {
		h.clearRefreshCookie(c)
		failure(c, http.StatusUnauthorized, "Refresh token is invalid or expired")
		return
	}
	h.setRefreshCookie(c, result.RefreshToken, result.RefreshExpiresAt)
	success(c, http.StatusOK, "Session refreshed", gin.H{"accessToken": result.AccessToken})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	cookie, _ := c.Cookie("teamflow_refresh")
	if err := h.service.Logout(c.Request.Context(), cookie); err != nil {
		internalError(c)
		return
	}
	h.clearRefreshCookie(c)
	success(c, http.StatusOK, "Logged out successfully", gin.H{})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	user, err := h.service.Me(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			failure(c, http.StatusNotFound, "User not found")
			return
		}
		internalError(c)
		return
	}
	success(c, http.StatusOK, "Current user retrieved", gin.H{"user": user})
}

func (h *AuthHandler) setRefreshCookie(c *gin.Context, token string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("teamflow_refresh", token, maxAge, "/api/v1/auth", "", h.cfg.CookieSecure, true)
}

func (h *AuthHandler) clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("teamflow_refresh", "", -1, "/api/v1/auth", "", h.cfg.CookieSecure, true)
}
