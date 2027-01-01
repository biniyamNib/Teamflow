package repositories

import (
	"context"
	"errors"
	"fmt"

	"teamflow-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ActivityRepository struct {
	DB *pgxpool.Pool
}

func NewActivityRepository(db *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{DB: db}
}

type CreateActivityInput struct {
	WorkspaceID string
	UserID      *string
	Action      string
	Target      string
	ProjectID   *string
	TaskID      *string
}

func (r *ActivityRepository) Create(
	ctx context.Context,
	input CreateActivityInput,
) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO activities (
			workspace_id,
			user_id,
			project_id,
			task_id,
			action,
			target
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		input.WorkspaceID,
		input.UserID,
		input.ProjectID,
		input.TaskID,
		input.Action,
		input.Target,
	)

	return err
}

func (r *ActivityRepository) List(
	ctx context.Context,
	workspaceID string,
	limit int,
) ([]models.Activity, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT
			a.id,
			a.workspace_id,
			a.user_id,
			COALESCE(u.name, 'Former member'),
			a.action,
			a.target,
			a.project_id,
			a.task_id,
			a.created_at
		FROM activities a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.workspace_id = $1
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $2
	`, workspaceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	activities := make([]models.Activity, 0)

	for rows.Next() {
		activity, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}

		activities = append(activities, activity)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return activities, nil
}

type activityScanner interface {
	Scan(dest ...any) error
}

func scanActivity(rows pgx.Rows) (models.Activity, error) {
	return scanActivityRow(rows)
}

func scanActivityRow(row activityScanner) (models.Activity, error) {
	var activity models.Activity
	var userID pgtype.UUID
	var projectID pgtype.UUID
	var taskID pgtype.UUID

	err := row.Scan(
		&activity.ID,
		&activity.WorkspaceID,
		&userID,
		&activity.UserName,
		&activity.Action,
		&activity.Target,
		&projectID,
		&taskID,
		&activity.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Activity{}, ErrNotFound
		}

		return models.Activity{}, err
	}

	activity.UserID = activityUUIDString(userID)
	activity.ProjectID = activityUUIDString(projectID)
	activity.TaskID = activityUUIDString(taskID)

	return activity, nil
}

func activityUUIDString(value pgtype.UUID) *string {
	if !value.Valid {
		return nil
	}

	id := fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		value.Bytes[0:4],
		value.Bytes[4:6],
		value.Bytes[6:8],
		value.Bytes[8:10],
		value.Bytes[10:16],
	)

	return &id
}

func (r *ActivityRepository) GetWorkspaceRole(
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
