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
	tokenService := services.NewTokenService(
		cfg.JWTSecret,
		cfg.AccessTokenTTL,
		cfg.RefreshTokenTTL,
	)
	authService := services.NewAuthService(authRepo, tokenService)
	authHandler := handlers.NewAuthHandler(authService, cfg)
	workspaceHandler := handlers.NewWorkspaceHandler(authService)

	// Activity dependencies first
	activityRepo := repositories.NewActivityRepository(db)
	activityService := services.NewActivityService(activityRepo)
	activityHandler := handlers.NewActivityHandler(activityService)

	// Project dependencies
	projectRepo := repositories.NewProjectRepository(db)
	projectService := services.NewProjectService(projectRepo, activityService)
	projectHandler := handlers.NewProjectHandler(projectService)

	// Task dependencies
	taskRepo := repositories.NewTaskRepository(db)
	taskService := services.NewTaskService(taskRepo, activityService)
	taskHandler := handlers.NewTaskHandler(taskService)

	// Member dependencies
	memberRepo := repositories.NewWorkspaceMemberRepository(db)
	memberService := services.NewWorkspaceMemberService(memberRepo, activityService)
	memberHandler := handlers.NewWorkspaceMemberHandler(memberService)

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
	workspaces.PUT("/:workspaceID", workspaceHandler.Update)
	workspaces.DELETE("/:workspaceID", workspaceHandler.Delete)

	projects := workspaces.Group("/:workspaceID/projects")
	projects.GET("", projectHandler.List)
	projects.POST("", projectHandler.Create)
	projects.GET("/:projectID", projectHandler.Get)
	projects.PUT("/:projectID", projectHandler.Update)
	projects.DELETE("/:projectID", projectHandler.Delete)

	tasks := workspaces.Group("/:workspaceID/tasks")
	tasks.GET("", taskHandler.List)
	tasks.POST("", taskHandler.Create)
	tasks.GET("/:taskID", taskHandler.Get)
	tasks.PUT("/:taskID", taskHandler.Update)
	tasks.DELETE("/:taskID", taskHandler.Delete)

	members := workspaces.Group("/:workspaceID/members")
	members.GET("", memberHandler.List)
	members.POST("", memberHandler.Add)
	members.PATCH("/:userID", memberHandler.UpdateRole)
	members.DELETE("/:userID", memberHandler.Remove)

	activities := workspaces.Group("/:workspaceID/activities")
	activities.GET("", activityHandler.List)

}
