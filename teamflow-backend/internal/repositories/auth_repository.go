package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"teamflow-backend/internal/models"
)

var ErrNotFound = errors.New("record not found")

type AuthRepository struct {
	DB *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{DB: db}
}

func (r *AuthRepository) CreateUserAndWorkspace(ctx context.Context, name, email, passwordHash, workspaceName string) (models.User, models.Workspace, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return models.User{}, models.Workspace{}, fmt.Errorf("begin registration transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var user models.User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at
	`, name, email, passwordHash).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		return models.User{}, models.Workspace{}, err
	}

	var workspace models.Workspace
	err = tx.QueryRow(ctx, `
		INSERT INTO workspaces (name, description, owner_id)
		VALUES ($1, '', $2)
		RETURNING id, name, description, created_at
	`, workspaceName, user.ID).Scan(&workspace.ID, &workspace.Name, &workspace.Description, &workspace.CreatedAt)
	if err != nil {
		return models.User{}, models.Workspace{}, err
	}
	workspace.Role = "owner"

	_, err = tx.Exec(ctx, `
		INSERT INTO workspace_members (workspace_id, user_id, role)
		VALUES ($1, $2, 'owner')
	`, workspace.ID, user.ID)
	if err != nil {
		return models.User{}, models.Workspace{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.User{}, models.Workspace{}, fmt.Errorf("commit registration: %w", err)
	}
	return user, workspace, nil
}

func (r *AuthRepository) FindUserByEmail(ctx context.Context, email string) (models.User, string, error) {
	var user models.User
	var passwordHash string
	err := r.DB.QueryRow(ctx, `
		SELECT id, name, email, password_hash, created_at
		FROM users WHERE email = $1
	`, email).Scan(&user.ID, &user.Name, &user.Email, &passwordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, "", ErrNotFound
	}
	if err != nil {
		return models.User{}, "", err
	}
	return user, passwordHash, nil
}

func (r *AuthRepository) FindUserByID(ctx context.Context, userID string) (models.User, error) {
	var user models.User
	err := r.DB.QueryRow(ctx, `
		SELECT id, name, email, created_at FROM users WHERE id = $1
	`, userID).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return user, err
}

func (r *AuthRepository) StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

type RefreshRecord struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

func (r *AuthRepository) RotateRefreshToken(ctx context.Context, oldHash, newHash string, newExpiry time.Time) (string, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var record RefreshRecord
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, expires_at
		FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
		FOR UPDATE
	`, oldHash).Scan(&record.ID, &record.UserID, &record.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	_, err = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, record.ID)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, record.UserID, newHash, newExpiry)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return record.UserID, nil
}

func (r *AuthRepository) FindRefreshTokenUser(
	ctx context.Context,
	tokenHash string,
) (string, error) {
	var userID string

	err := r.DB.QueryRow(ctx, `
        SELECT user_id
        FROM refresh_tokens
        WHERE token_hash = $1
          AND revoked_at IS NULL
          AND expires_at > NOW()
    `, tokenHash).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}

	if err != nil {
		return "", err
	}

	return userID, nil
}

func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.DB.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	return err
}

func (r *AuthRepository) ListWorkspaces(ctx context.Context, userID string) ([]models.Workspace, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT w.id, w.name, w.description, wm.role, w.created_at
		FROM workspaces w
		INNER JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE wm.user_id = $1
		ORDER BY w.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	workspaces := make([]models.Workspace, 0)
	for rows.Next() {
		var workspace models.Workspace
		if err := rows.Scan(&workspace.ID, &workspace.Name, &workspace.Description, &workspace.Role, &workspace.CreatedAt); err != nil {
			return nil, err
		}
		workspaces = append(workspaces, workspace)
	}
	return workspaces, rows.Err()
}

func (r *AuthRepository) CreateWorkspace(ctx context.Context, userID, name, description string) (models.Workspace, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return models.Workspace{}, err
	}
	defer tx.Rollback(ctx)

	var workspace models.Workspace
	err = tx.QueryRow(ctx, `
		INSERT INTO workspaces (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, created_at
	`, name, description, userID).Scan(&workspace.ID, &workspace.Name, &workspace.Description, &workspace.CreatedAt)
	if err != nil {
		return models.Workspace{}, err
	}
	workspace.Role = "owner"

	_, err = tx.Exec(ctx, `
		INSERT INTO workspace_members (workspace_id, user_id, role)
		VALUES ($1, $2, 'owner')
	`, workspace.ID, userID)
	if err != nil {
		return models.Workspace{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Workspace{}, err
	}
	return workspace, nil
}

func (r *AuthRepository) FindWorkspaceForMember(ctx context.Context, workspaceID, userID string) (models.Workspace, error) {
	var workspace models.Workspace
	err := r.DB.QueryRow(ctx, `
		SELECT w.id, w.name, w.description, wm.role, w.created_at
		FROM workspaces w
		INNER JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE w.id = $1 AND wm.user_id = $2
	`, workspaceID, userID).Scan(&workspace.ID, &workspace.Name, &workspace.Description, &workspace.Role, &workspace.CreatedAt)
	// if err != nil {
	// 	fmt.Printf("FindWorkspaceMember error: %v\n", err)
	// }
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Workspace{}, ErrNotFound
	}
	return workspace, err
}

func (r *AuthRepository) UpdateWorkspace(
    ctx context.Context,
    workspaceID, userID, name, description string,
) (models.Workspace, error) {
    var workspace models.Workspace

    err := r.DB.QueryRow(ctx, `
        UPDATE workspaces w
        SET
            name = $3,
            description = $4,
            updated_at = NOW()
        FROM workspace_members wm
        WHERE w.id = $1
          AND wm.workspace_id = w.id
          AND wm.user_id = $2
          AND wm.role IN ('owner', 'admin')
        RETURNING w.id, w.name, w.description, wm.role, w.created_at
    `, workspaceID, userID, name, description).Scan(
        &workspace.ID,
        &workspace.Name,
        &workspace.Description,
        &workspace.Role,
        &workspace.CreatedAt,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return models.Workspace{}, ErrNotFound
    }

    if err != nil {
        return models.Workspace{}, err
    }

    return workspace, nil
}

func (r *AuthRepository) DeleteWorkspace(
    ctx context.Context,
    workspaceID, userID string,
) error {
    result, err := r.DB.Exec(ctx, `
        DELETE FROM workspaces
        WHERE id = $1 AND owner_id = $2
    `, workspaceID, userID)

    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return ErrNotFound
    }

    return nil
}

