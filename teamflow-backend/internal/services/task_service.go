package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"teamflow-backend/internal/models"
	"teamflow-backend/internal/repositories"
)

var (
	ErrTaskInvalidInput = errors.New("invalid task input")
	ErrTaskForbidden    = errors.New("insufficient permissions to delete task")
)

type TaskService struct {
	repo *repositories.TaskRepository
}

func NewTaskService(repo *repositories.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

type TaskInput struct {
	ProjectID   *string
	Title       string
	Description string
	Status      string
	Priority    string
	AssigneeID  *string
	DueDate     *string
}

type TaskFilters struct {
	ProjectID  string
	Status     string
	AssigneeID string
}

func (s *TaskService) List(
	ctx context.Context,
	userID string,
	workspaceID string,
	filters TaskFilters,
) ([]models.Task, error) {
	if !validUUID(workspaceID) {
		return nil, ErrTaskInvalidInput
	}

	if filters.ProjectID != "" && !validUUID(filters.ProjectID) {
		return nil, ErrTaskInvalidInput
	}

	if filters.AssigneeID != "" && !validUUID(filters.AssigneeID) {
		return nil, ErrTaskInvalidInput
	}

	if filters.Status != "" && !validTaskStatus(filters.Status) {
		return nil, ErrTaskInvalidInput
	}

	return s.repo.List(
		ctx,
		userID,
		workspaceID,
		filters.ProjectID,
		filters.Status,
		filters.AssigneeID,
	)
}

func (s *TaskService) Get(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
) (models.Task, error) {
	if !validUUID(workspaceID) || !validUUID(taskID) {
		return models.Task{}, ErrTaskInvalidInput
	}

	return s.repo.Get(ctx, userID, workspaceID, taskID)
}

func (s *TaskService) Create(
	ctx context.Context,
	userID string,
	workspaceID string,
	input TaskInput,
) (models.Task, error) {
	if !validUUID(workspaceID) {
		return models.Task{}, ErrTaskInvalidInput
	}

	task, err := validateTaskInput(input)
	if err != nil {
		return models.Task{}, err
	}

	return s.repo.Create(ctx, userID, workspaceID, task)
}

func (s *TaskService) Update(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
	input TaskInput,
) (models.Task, error) {
	if !validUUID(workspaceID) || !validUUID(taskID) {
		return models.Task{}, ErrTaskInvalidInput
	}

	task, err := validateTaskInput(input)
	if err != nil {
		return models.Task{}, err
	}

	return s.repo.Update(ctx, userID, workspaceID, taskID, task)
}

func (s *TaskService) Delete(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
) error {
	if !validUUID(workspaceID) || !validUUID(taskID) {
		return ErrTaskInvalidInput
	}

	task, err := s.repo.Get(ctx, userID, workspaceID, taskID)
	if err != nil {
		return err
	}

	role, err := s.repo.GetWorkspaceRole(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	isAdmin := role == "owner" || role == "admin"
	isCreator := task.CreatedBy != nil && *task.CreatedBy == userID

	if !isAdmin && !isCreator {
		return ErrTaskForbidden
	}

	return s.repo.Delete(ctx, userID, workspaceID, taskID)
}

func validateTaskInput(input TaskInput) (models.Task, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	status := strings.TrimSpace(input.Status)
	priority := strings.TrimSpace(input.Priority)

	if len(title) < 2 || len(title) > 200 {
		return models.Task{}, ErrTaskInvalidInput
	}

	if len(description) > 5000 {
		return models.Task{}, ErrTaskInvalidInput
	}

	if status == "" {
		status = "todo"
	}

	if priority == "" {
		priority = "medium"
	}

	if !validTaskStatus(status) || !validTaskPriority(priority) {
		return models.Task{}, ErrTaskInvalidInput
	}

	projectID, err := normalizeOptionalUUID(input.ProjectID)
	if err != nil {
		return models.Task{}, err
	}

	assigneeID, err := normalizeOptionalUUID(input.AssigneeID)
	if err != nil {
		return models.Task{}, err
	}

	dueDate, err := normalizeTaskDate(input.DueDate)
	if err != nil {
		return models.Task{}, err
	}

	return models.Task{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Status:      status,
		Priority:    priority,
		AssigneeID:  assigneeID,
		DueDate:     dueDate,
	}, nil
}

func validTaskStatus(status string) bool {
	switch status {
	case "todo", "in_progress", "completed":
		return true
	default:
		return false
	}
}

func validTaskPriority(priority string) bool {
	switch priority {
	case "low", "medium", "high", "urgent":
		return true
	default:
		return false
	}
}

func normalizeOptionalUUID(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	id := strings.TrimSpace(*value)
	if !validUUID(id) {
		return nil, ErrTaskInvalidInput
	}

	return &id, nil
}

func normalizeTaskDate(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	date := strings.TrimSpace(*value)

	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, ErrTaskInvalidInput
	}

	formatted := parsed.Format("2006-01-02")
	return &formatted, nil
}
