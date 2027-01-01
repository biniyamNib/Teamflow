package services

import (
	"context"
	"errors"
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
	repo *repositories.ProjectRepository
}

func NewProjectService(repo *repositories.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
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

	return s.repo.Create(ctx, userID, workspaceID, project)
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

	return s.repo.Update(ctx, userID, workspaceID, projectID, project)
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

	return s.repo.Delete(ctx, userID, workspaceID, projectID)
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
