package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"teamflow-backend/internal/models"
	"teamflow-backend/internal/repositories"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidInput       = errors.New("invalid input")
)

var ErrWorkspaceNameTaken = errors.New(
    "a workspace with this name already exists",
)

type AuthService struct {
	repo   *repositories.AuthRepository
	tokens *TokenService
}

func NewAuthService(repo *repositories.AuthRepository, tokens *TokenService) *AuthService {
	return &AuthService{repo: repo, tokens: tokens}
}

type AuthResult struct {
	User             models.User
	Workspace        models.Workspace
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

func (s *AuthService) Register(ctx context.Context, name, email, password, workspaceName string) (AuthResult, error) {
	name, email, workspaceName = strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(workspaceName)
	if len(name) < 2 || len(name) > 100 || !strings.Contains(email, "@") || len(email) > 254 ||
		len(password) < 8 || len([]byte(password)) > 72 || len(workspaceName) < 2 || len(workspaceName) > 100 {
		return AuthResult{}, ErrInvalidInput
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}

	user, workspace, err := s.repo.CreateUserAndWorkspace(ctx, name, email, string(hash), workspaceName)
	if err != nil {
		// PostgreSQL unique violation (users.email).
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return AuthResult{}, ErrEmailTaken
		}
		return AuthResult{}, err
	}
	return s.issueTokens(ctx, user, workspace)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return AuthResult{}, ErrInvalidInput
	}
	user, passwordHash, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthResult{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	return s.issueTokens(ctx, user, models.Workspace{})
}

func (s *AuthService) Refresh(ctx context.Context, oldToken string) (AuthResult, error) {
	if oldToken == "" {
		return AuthResult{}, repositories.ErrNotFound
	}

	// 1. Generate the replacement refresh token.
	newToken, err := s.tokens.NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}

	// 2. Generate the replacement access token.
	// Do this BEFORE modifying the database.
	// If signing fails, the old refresh token remains valid.
	userID, err := s.repo.FindRefreshTokenUser(
		ctx,
		HashRefreshToken(oldToken),
	)
	if err != nil {
		return AuthResult{}, err
	}

	accessToken, err := s.tokens.NewAccessToken(userID)
	if err != nil {
		return AuthResult{}, err
	}

	// 3. Calculate the new refresh-token expiration.
	expires := s.tokens.RefreshExpiry()

	// 4. Atomically revoke the old token and store the new one.
	_, err = s.repo.RotateRefreshToken(
		ctx,
		HashRefreshToken(oldToken),
		HashRefreshToken(newToken),
		expires,
	)
	if err != nil {
		return AuthResult{}, err
	}

	// 5. Return the replacement credentials.
	return AuthResult{
		AccessToken:      accessToken,
		RefreshToken:     newToken,
		RefreshExpiresAt: expires,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.repo.RevokeRefreshToken(ctx, HashRefreshToken(refreshToken))
}

func (s *AuthService) Me(ctx context.Context, userID string) (models.User, error) {
	return s.repo.FindUserByID(ctx, userID)
}

func (s *AuthService) ListWorkspaces(ctx context.Context, userID string) ([]models.Workspace, error) {
	return s.repo.ListWorkspaces(ctx, userID)
}

func (s *AuthService) CreateWorkspace(
    ctx context.Context,
    userID, name, description string,
) (models.Workspace, error) {
    name = strings.TrimSpace(name)
    description = strings.TrimSpace(description)

    if len(name) < 2 || len(name) > 100 || len(description) > 500 {
        return models.Workspace{}, ErrInvalidInput
    }

    workspace, err := s.repo.CreateWorkspace(ctx, userID, name, description)
    if err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) &&
            pgErr.Code == "23505" &&
            pgErr.ConstraintName == "unique_workspace_name_per_owner" {
            return models.Workspace{}, ErrWorkspaceNameTaken
        }

        return models.Workspace{}, err
    }

    return workspace, nil
}

func (s *AuthService) GetWorkspace(ctx context.Context, workspaceID, userID string) (models.Workspace, error) {
	return s.repo.FindWorkspaceForMember(ctx, workspaceID, userID)
}

func (s *AuthService) issueTokens(ctx context.Context, user models.User, workspace models.Workspace) (AuthResult, error) {
	access, err := s.tokens.NewAccessToken(user.ID)
	if err != nil {
		return AuthResult{}, err
	}
	refresh, err := s.tokens.NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	expires := s.tokens.RefreshExpiry()
	if err := s.repo.StoreRefreshToken(ctx, user.ID, HashRefreshToken(refresh), expires); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User: user, Workspace: workspace, AccessToken: access,
		RefreshToken: refresh, RefreshExpiresAt: expires,
	}, nil
}

func (s *AuthService) UpdateWorkspace(
    ctx context.Context,
    workspaceID, userID, name, description string,
) (models.Workspace, error) {
    name = strings.TrimSpace(name)
    description = strings.TrimSpace(description)

    if len(name) < 2 || len(name) > 100 || len(description) > 500 {
        return models.Workspace{}, ErrInvalidInput
    }

    workspace, err := s.repo.UpdateWorkspace(
        ctx,
        workspaceID,
        userID,
        name,
        description,
    )

    if err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) &&
            pgErr.Code == "23505" &&
            pgErr.ConstraintName == "unique_workspace_name_per_owner" {
            return models.Workspace{}, ErrWorkspaceNameTaken
        }

        return models.Workspace{}, err
    }

    return workspace, nil
}

func (s *AuthService) DeleteWorkspace(
    ctx context.Context,
    workspaceID, userID string,
) error {
    return s.repo.DeleteWorkspace(ctx, workspaceID, userID)
}

