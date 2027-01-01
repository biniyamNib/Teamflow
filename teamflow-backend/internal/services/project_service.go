package services

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"time"

	"teamflow-backend/internal/models"
	"teamflow-backend/internal/repositories"
)

var (
	ErrProjectInvalidInput = errors.New("invalid project input")
	ErrProjectForbidden    = errors.New("insufficient workspace permissions")
)

var uuidPattern = regexp.MustCompile(
	`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

type ProjectService struct {
	repo            *repositories.ProjectRepository
	activityService *ActivityService
}

// func NewProjectService(repo *repositories.ProjectRepository) *ProjectService {
// 	return &ProjectService{repo: repo}
// }

func NewProjectService(
	repo *repositories.ProjectRepository,
	activityService *ActivityService,
) *ProjectService {
	return &ProjectService{
		repo:            repo,
		activityService: activityService,
	}
}

type ProjectInput struct {
	Name        string
	Description string
	Status      string
	StartDate   *string
	DueDate     *string
}

func (s *ProjectService) List(
	ctx context.Context,
	userID string,
	workspaceID string,
) ([]models.Project, error) {
	if !validUUID(workspaceID) {
		return nil, ErrProjectInvalidInput
	}

	return s.repo.List(ctx, userID, workspaceID)
}

func (s *ProjectService) Get(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
) (models.Project, error) {
	if !validUUID(workspaceID) || !validUUID(projectID) {
		return models.Project{}, ErrProjectInvalidInput
	}

	return s.repo.Get(ctx, userID, workspaceID, projectID)
}

func (s *ProjectService) Create(
	ctx context.Context,
	userID string,
	workspaceID string,
	input ProjectInput,
) (models.Project, error) {
	if !validUUID(workspaceID) {
		return models.Project{}, ErrProjectInvalidInput
	}

	project, err := validateProjectInput(input)
	if err != nil {
		return models.Project{}, err
	}

	role, err := s.repo.GetWorkspaceRole(ctx, userID, workspaceID)
	if err != nil {
		return models.Project{}, err
	}

	if !canManageProjects(role) {
		return models.Project{}, ErrProjectForbidden
	}

	// return s.repo.Create(ctx, userID, workspaceID, project)

	created, err := s.repo.Create(ctx, userID, workspaceID, project)
	if err != nil {
		return models.Project{}, err
	}

	userIDPtr := &userID
	projectIDPtr := &created.ID

	if err := s.activityService.Record(ctx, repositories.CreateActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userIDPtr,
		ProjectID:   projectIDPtr,
		Action:      "project_created",
		Target:      created.Name,
	}); err != nil {
		log.Printf("failed to record project creation activity: %v", err)
	}

	return created, nil
}

func (s *ProjectService) Update(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
	input ProjectInput,
) (models.Project, error) {
	if !validUUID(workspaceID) || !validUUID(projectID) {
		return models.Project{}, ErrProjectInvalidInput
	}

	project, err := validateProjectInput(input)
	if err != nil {
		return models.Project{}, err
	}

	role, err := s.repo.GetWorkspaceRole(ctx, userID, workspaceID)
	if err != nil {
		return models.Project{}, err
	}

	if !canManageProjects(role) {
		return models.Project{}, ErrProjectForbidden
	}

	// return s.repo.Update(ctx, userID, workspaceID, projectID, project)

	updated, err := s.repo.Update(ctx, userID, workspaceID, projectID, project)
	if err != nil {
		return models.Project{}, err
	}

	userIDPtr := &userID
	projectIDPtr := &updated.ID

	if err := s.activityService.Record(ctx, repositories.CreateActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userIDPtr,
		ProjectID:   projectIDPtr,
		Action:      "project_updated",
		Target:      updated.Name,
	}); err != nil {
		log.Printf("failed to record project update activity: %v", err)
	}

	return updated, nil

}

func (s *ProjectService) Delete(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
) error {
	if !validUUID(workspaceID) || !validUUID(projectID) {
		return ErrProjectInvalidInput
	}

	role, err := s.repo.GetWorkspaceRole(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	if !canManageProjects(role) {
		return ErrProjectForbidden
	}

	// Retrieve project information before deletion.
	project, err := s.repo.Get(ctx, userID, workspaceID, projectID)
	if err != nil {
		return err
	}

	// Delete the project.
	if err := s.repo.Delete(ctx, userID, workspaceID, projectID); err != nil {
		return err
	}

	// Record deletion activity.
	userIDPtr := &userID
	projectIDPtr := &project.ID

	if err := s.activityService.Record(ctx, repositories.CreateActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userIDPtr,
		ProjectID:   projectIDPtr,
		Action:      "project_deleted",
		Target:      project.Name,
	}); err != nil {
		log.Printf("failed to record project deletion activity: %v", err)
	}

	return nil
}

func validateProjectInput(input ProjectInput) (models.Project, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	status := strings.TrimSpace(input.Status)

	if len(name) < 2 || len(name) > 150 {
		return models.Project{}, ErrProjectInvalidInput
	}

	if status == "" {
		status = "planning"
	}

	switch status {
	case "planning", "in_progress", "completed", "cancelled":
	default:
		return models.Project{}, ErrProjectInvalidInput
	}

	startDate, err := parseProjectDate(input.StartDate)
	if err != nil {
		return models.Project{}, err
	}

	dueDate, err := parseProjectDate(input.DueDate)
	if err != nil {
		return models.Project{}, err
	}

	if startDate != nil && dueDate != nil {
		start, _ := time.Parse("2006-01-02", *startDate)
		due, _ := time.Parse("2006-01-02", *dueDate)

		if due.Before(start) {
			return models.Project{}, ErrProjectInvalidInput
		}
	}

	return models.Project{
		Name:        name,
		Description: description,
		Status:      status,
		StartDate:   startDate,
		DueDate:     dueDate,
	}, nil
}

func parseProjectDate(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	date := strings.TrimSpace(*value)

	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, ErrProjectInvalidInput
	}

	formatted := parsed.Format("2006-01-02")
	return &formatted, nil
}

func canManageProjects(role string) bool {
	return role == "owner" || role == "admin"
}

func validUUID(value string) bool {
	return uuidPattern.MatchString(value)
}
