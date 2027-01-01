package services

import (
	"context"
	"errors"
	"log"
	"net/mail"
	"strings"

	"teamflow-backend/internal/models"
	"teamflow-backend/internal/repositories"
)

var (
	ErrMemberInvalidInput = errors.New("invalid member input")
	ErrMemberForbidden    = errors.New("insufficient membership permissions")
)

type WorkspaceMemberService struct {
	repo            *repositories.WorkspaceMemberRepository
	activityService *ActivityService
}

func NewWorkspaceMemberService(
	repo *repositories.WorkspaceMemberRepository,
	activityService *ActivityService,
) *WorkspaceMemberService {
	return &WorkspaceMemberService{
		repo:            repo,
		activityService: activityService,
	}
}

type AddMemberInput struct {
	Email string
	Role  string
}

func (s *WorkspaceMemberService) List(
	ctx context.Context,
	workspaceID string,
	actorID string,
) ([]models.WorkspaceMember, error) {
	if !validUUID(workspaceID) {
		return nil, ErrMemberInvalidInput
	}

	_, err := s.repo.GetWorkspaceRole(ctx, workspaceID, actorID)
	if err != nil {
		return nil, err
	}

	return s.repo.List(ctx, workspaceID)
}

func (s *WorkspaceMemberService) Add(
	ctx context.Context,
	workspaceID string,
	actorID string,
	input AddMemberInput,
) (models.WorkspaceMember, error) {
	if !validUUID(workspaceID) {
		return models.WorkspaceMember{}, ErrMemberInvalidInput
	}

	parsedEmail, err := mail.ParseAddress(input.Email)
	if err != nil {
		return models.WorkspaceMember{}, ErrMemberInvalidInput
	}

	email := strings.ToLower(strings.TrimSpace(parsedEmail.Address))
	role := strings.TrimSpace(input.Role)

	if role == "" {
		role = "member"
	}

	if role != "member" && role != "admin" {
		return models.WorkspaceMember{}, ErrMemberInvalidInput
	}

	actorRole, err := s.repo.GetWorkspaceRole(ctx, workspaceID, actorID)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	if actorRole != "owner" && actorRole != "admin" {
		return models.WorkspaceMember{}, ErrMemberForbidden
	}

	if role == "admin" && actorRole != "owner" {
		return models.WorkspaceMember{}, ErrMemberForbidden
	}

	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	if user.ID == actorID {
		return models.WorkspaceMember{}, repositories.ErrAlreadyMember
	}

	if err := s.repo.Add(ctx, workspaceID, user.ID, role); err != nil {
		return models.WorkspaceMember{}, err
	}

	created, err := s.repo.GetMember(ctx, workspaceID, user.ID)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	s.recordMemberActivity(
		ctx,
		actorID,
		workspaceID,
		"member_added",
		created.Name,
	)

	return created, nil
}

func (s *WorkspaceMemberService) UpdateRole(
	ctx context.Context,
	workspaceID string,
	actorID string,
	targetUserID string,
	role string,
) (models.WorkspaceMember, error) {
	if !validUUID(workspaceID) || !validUUID(targetUserID) {
		return models.WorkspaceMember{}, ErrMemberInvalidInput
	}

	role = strings.TrimSpace(role)
	if role != "member" && role != "admin" {
		return models.WorkspaceMember{}, ErrMemberInvalidInput
	}

	actorRole, err := s.repo.GetWorkspaceRole(ctx, workspaceID, actorID)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	if actorRole != "owner" {
		return models.WorkspaceMember{}, ErrMemberForbidden
	}

	updated, err := s.repo.UpdateRole(
		ctx,
		workspaceID,
		targetUserID,
		role,
	)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	s.recordMemberActivity(
		ctx,
		actorID,
		workspaceID,
		"member_role_updated",
		updated.Name,
	)

	return updated, nil
}

func (s *WorkspaceMemberService) Remove(
	ctx context.Context,
	workspaceID string,
	actorID string,
	targetUserID string,
) error {
	if !validUUID(workspaceID) || !validUUID(targetUserID) {
		return ErrMemberInvalidInput
	}

	if actorID == targetUserID {
		return ErrMemberForbidden
	}

	actorRole, err := s.repo.GetWorkspaceRole(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}

	if actorRole != "owner" && actorRole != "admin" {
		return ErrMemberForbidden
	}

	target, err := s.repo.GetMember(ctx, workspaceID, targetUserID)
	if err != nil {
		return err
	}

	if target.Role == "owner" {
		return ErrMemberForbidden
	}

	if actorRole == "admin" && target.Role != "member" {
		return ErrMemberForbidden
	}

	if err := s.repo.Remove(ctx, workspaceID, targetUserID); err != nil {
		return err
	}

	s.recordMemberActivity(
		ctx,
		actorID,
		workspaceID,
		"member_removed",
		target.Name,
	)

	return nil
}

// recordMemberActivity records activity on a best-effort basis.
func (s *WorkspaceMemberService) recordMemberActivity(
	ctx context.Context,
	actorID string,
	workspaceID string,
	action string,
	target string,
) {
	actorIDValue := actorID

	err := s.activityService.Record(ctx, repositories.CreateActivityInput{
		WorkspaceID: workspaceID,
		UserID:      &actorIDValue,
		Action:      action,
		Target:      target,
	})

	if err != nil {
		log.Printf("failed to record member activity (%s): %v", action, err)
	}
}
