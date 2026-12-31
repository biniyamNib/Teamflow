package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"teamflow-backend/internal/config"
	"teamflow-backend/internal/handlers"
	"teamflow-backend/internal/middleware"
	"teamflow-backend/internal/repositories"
	"teamflow-backend/internal/services"
)

func Register(router *gin.Engine, db *pgxpool.Pool, cfg config.Config) {
	router.Use(middleware.CORS(cfg.FrontendOrigin))

	healthHandler := handlers.NewHealthHandler(db)
	authRepo := repositories.NewAuthRepository(db)
	tokenService := services.NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authService := services.NewAuthService(authRepo, tokenService)
	authHandler := handlers.NewAuthHandler(authService, cfg)
	workspaceHandler := handlers.NewWorkspaceHandler(authService)

	api := router.Group("/api/v1")
	api.GET("/health", healthHandler.Check)

	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/logout", authHandler.Logout)
	auth.GET("/me", middleware.RequireAuth(cfg.JWTSecret), authHandler.Me)

	workspaces := api.Group("/workspaces")
	workspaces.Use(middleware.RequireAuth(cfg.JWTSecret))
	workspaces.GET("", workspaceHandler.List)
	workspaces.POST("", workspaceHandler.Create)
	workspaces.GET("/:workspaceID", workspaceHandler.Get)
	workspaces.GET("", workspaceHandler.List)
	workspaces.POST("", workspaceHandler.Create)
	workspaces.GET("/:workspaceID", workspaceHandler.Get)
	workspaces.PUT("/:workspaceID", workspaceHandler.Update)
	workspaces.DELETE("/:workspaceID", workspaceHandler.Delete)
}
