package services

import (
	"context"
	"errors"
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
	repo *repositories.WorkspaceMemberRepository
}

func NewWorkspaceMemberService(
	repo *repositories.WorkspaceMemberRepository,
) *WorkspaceMemberService {
	return &WorkspaceMemberService{repo: repo}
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

	err = s.repo.Add(ctx, workspaceID, user.ID, role)
	if err != nil {
		return models.WorkspaceMember{}, err
	}

	return s.repo.GetMember(ctx, workspaceID, user.ID)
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

	return s.repo.UpdateRole(ctx, workspaceID, targetUserID, role)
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

	return s.repo.Remove(ctx, workspaceID, targetUserID)
}
