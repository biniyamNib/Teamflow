package repositories

import (
	"context"
	"errors"
	"strings"

	"teamflow-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMemberUserNotFound = errors.New("registered user not found")
	ErrAlreadyMember      = errors.New("user is already a workspace member")
)

type WorkspaceMemberRepository struct {
	DB *pgxpool.Pool
}

func NewWorkspaceMemberRepository(db *pgxpool.Pool) *WorkspaceMemberRepository {
	return &WorkspaceMemberRepository{DB: db}
}

func (r *WorkspaceMemberRepository) GetWorkspaceRole(
	ctx context.Context,
	workspaceID string,
	userID string,
) (string, error) {
	var role string

	err := r.DB.QueryRow(ctx, `
		SELECT role
		FROM workspace_members
		WHERE workspace_id = $1 AND user_id = $2
	`, workspaceID, userID).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}

	return role, err
}

func (r *WorkspaceMemberRepository) List(
	ctx context.Context,
	workspaceID string,
) ([]models.WorkspaceMember, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT
			wm.id,
			u.id,
			u.name,
			u.email,
			wm.role,
			wm.created_at
		FROM workspace_members wm
		INNER JOIN users u ON u.id = wm.user_id
		WHERE wm.workspace_id = $1
		ORDER BY
			CASE wm.role
				WHEN 'owner' THEN 1
				WHEN 'admin' THEN 2
				ELSE 3
			END,
			wm.created_at ASC
	`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]models.WorkspaceMember, 0)

	for rows.Next() {
		var member models.WorkspaceMember

		err := rows.Scan(
			&member.ID,
			&member.UserID,
			&member.Name,
			&member.Email,
			&member.Role,
			&member.JoinedAt,
		)
		if err != nil {
			return nil, err
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return members, nil
}

func (r *WorkspaceMemberRepository) FindUserByEmail(
	ctx context.Context,
	email string,
) (models.User, error) {
	var user models.User

	err := r.DB.QueryRow(ctx, `
		SELECT id, name, email, created_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`, strings.TrimSpace(email)).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrMemberUserNotFound
	}

	return user, err
}

func (r *WorkspaceMemberRepository) Add(
	ctx context.Context,
	workspaceID string,
	userID string,
	role string,
) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO workspace_members (
			workspace_id,
			user_id,
			role
		)
		VALUES ($1, $2, $3)
	`, workspaceID, userID, role)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyMember
		}

		return err
	}

	return nil
}

func (r *WorkspaceMemberRepository) GetMember(
	ctx context.Context,
	workspaceID string,
	userID string,
) (models.WorkspaceMember, error) {
	var member models.WorkspaceMember

	err := r.DB.QueryRow(ctx, `
		SELECT
			wm.id,
			u.id,
			u.name,
			u.email,
			wm.role,
			wm.created_at
		FROM workspace_members wm
		INNER JOIN users u ON u.id = wm.user_id
		WHERE wm.workspace_id = $1 AND wm.user_id = $2
	`, workspaceID, userID).Scan(
		&member.ID,
		&member.UserID,
		&member.Name,
		&member.Email,
		&member.Role,
		&member.JoinedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.WorkspaceMember{}, ErrNotFound
	}

	return member, err
}

func (r *WorkspaceMemberRepository) UpdateRole(
	ctx context.Context,
	workspaceID string,
	userID string,
	role string,
) (models.WorkspaceMember, error) {
	tag, err := r.DB.Exec(ctx, `
		UPDATE workspace_members
		SET role = $1
		WHERE workspace_id = $2
			AND user_id = $3
			AND role <> 'owner'
	`, role, workspaceID, userID)

	if err != nil {
		return models.WorkspaceMember{}, err
	}

	if tag.RowsAffected() == 0 {
		return models.WorkspaceMember{}, ErrNotFound
	}

	return r.GetMember(ctx, workspaceID, userID)
}

func (r *WorkspaceMemberRepository) Remove(
	ctx context.Context,
	workspaceID string,
	userID string,
) error {
	tag, err := r.DB.Exec(ctx, `
		DELETE FROM workspace_members
		WHERE workspace_id = $1
			AND user_id = $2
			AND role <> 'owner'
	`, workspaceID, userID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
