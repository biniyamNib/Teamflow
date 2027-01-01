package services

import (
	"context"
	"errors"
	"strings"

	"teamflow-backend/internal/models"
	"teamflow-backend/internal/repositories"
)

var ErrActivityInvalidInput = errors.New("invalid activity input")

type ActivityService struct {
	repo *repositories.ActivityRepository
}

func NewActivityService(repo *repositories.ActivityRepository) *ActivityService {
	return &ActivityService{repo: repo}
}

func (s *ActivityService) List(
	ctx context.Context,
	userID string,
	workspaceID string,
	limit int,
) ([]models.Activity, error) {
	if !validUUID(workspaceID) {
		return nil, ErrActivityInvalidInput
	}

	_, err := s.repo.GetWorkspaceRole(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 20
	}

	if limit > 50 {
		limit = 50
	}

	return s.repo.List(ctx, workspaceID, limit)
}

// Record is intended for trusted backend operations, not a public endpoint.
func (s *ActivityService) Record(
	ctx context.Context,
	input repositories.CreateActivityInput,
) error {
	input.Action = strings.TrimSpace(input.Action)
	input.Target = strings.TrimSpace(input.Target)

	if !validUUID(input.WorkspaceID) ||
		input.Action == "" ||
		len(input.Action) > 100 ||
		len(input.Target) > 200 {
		return ErrActivityInvalidInput
	}

	if input.UserID != nil && !validUUID(*input.UserID) {
		return ErrActivityInvalidInput
	}

	if input.ProjectID != nil && !validUUID(*input.ProjectID) {
		return ErrActivityInvalidInput
	}

	if input.TaskID != nil && !validUUID(*input.TaskID) {
		return ErrActivityInvalidInput
	}

	return s.repo.Create(ctx, input)
}
