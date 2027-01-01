package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"teamflow-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	DB *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{DB: db}
}

func (r *TaskRepository) List(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
	status string,
	assigneeID string,
) ([]models.Task, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT
			t.id,
			t.workspace_id,
			t.project_id,
			t.title,
			t.description,
			t.status,
			t.priority,
			t.assignee_id,
			t.due_date,
			t.created_by,
			t.created_at,
			t.updated_at
		FROM tasks t
		INNER JOIN workspace_members wm
			ON wm.workspace_id = t.workspace_id
		WHERE t.workspace_id = $1
			AND wm.user_id = $2
			AND ($3 = '' OR t.project_id::text = $3)
			AND ($4 = '' OR t.status = $4)
			AND ($5 = '' OR t.assignee_id::text = $5)
		ORDER BY t.created_at DESC
	`, workspaceID, userID, projectID, status, assigneeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)

	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) Get(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
) (models.Task, error) {
	row := r.DB.QueryRow(ctx, `
		SELECT
			t.id,
			t.workspace_id,
			t.project_id,
			t.title,
			t.description,
			t.status,
			t.priority,
			t.assignee_id,
			t.due_date,
			t.created_by,
			t.created_at,
			t.updated_at
		FROM tasks t
		INNER JOIN workspace_members wm
			ON wm.workspace_id = t.workspace_id
		WHERE t.id = $1
			AND t.workspace_id = $2
			AND wm.user_id = $3
	`, taskID, workspaceID, userID)

	return scanTaskRow(row)
}

func (r *TaskRepository) Create(
	ctx context.Context,
	userID string,
	workspaceID string,
	task models.Task,
) (models.Task, error) {
	dueDate, err := taskDateParam(task.DueDate)
	if err != nil {
		return models.Task{}, err
	}

	row := r.DB.QueryRow(ctx, `
		INSERT INTO tasks (
			workspace_id,
			project_id,
			title,
			description,
			status,
			priority,
			assignee_id,
			due_date,
			created_by
		)
		SELECT
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		WHERE
			EXISTS (
				SELECT 1
				FROM workspace_members
				WHERE workspace_id = $1 AND user_id = $9
			)
			AND (
				$2::uuid IS NULL
				OR EXISTS (
					SELECT 1
					FROM projects
					WHERE id = $2 AND workspace_id = $1
				)
			)
			AND (
				$7::uuid IS NULL
				OR EXISTS (
					SELECT 1
					FROM workspace_members
					WHERE workspace_id = $1 AND user_id = $7
				)
			)
		RETURNING
			id,
			workspace_id,
			project_id,
			title,
			description,
			status,
			priority,
			assignee_id,
			due_date,
			created_by,
			created_at,
			updated_at
	`,
		workspaceID,
		task.ProjectID,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.AssigneeID,
		dueDate,
		userID,
	)

	created, err := scanTaskRow(row)
	if errors.Is(err, ErrNotFound) {
		return models.Task{}, ErrNotFound
	}

	return created, err
}

func (r *TaskRepository) Update(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
	task models.Task,
) (models.Task, error) {
	dueDate, err := taskDateParam(task.DueDate)
	if err != nil {
		return models.Task{}, err
	}

	row := r.DB.QueryRow(ctx, `
		UPDATE tasks t
		SET
			project_id = $1,
			title = $2,
			description = $3,
			status = $4,
			priority = $5,
			assignee_id = $6,
			due_date = $7,
			updated_at = NOW()
		WHERE t.id = $8
			AND t.workspace_id = $9
			AND EXISTS (
				SELECT 1
				FROM workspace_members
				WHERE workspace_id = $9 AND user_id = $10
			)
			AND (
				$1::uuid IS NULL
				OR EXISTS (
					SELECT 1
					FROM projects
					WHERE id = $1 AND workspace_id = $9
				)
			)
			AND (
				$6::uuid IS NULL
				OR EXISTS (
					SELECT 1
					FROM workspace_members
					WHERE workspace_id = $9 AND user_id = $6
				)
			)
		RETURNING
			t.id,
			t.workspace_id,
			t.project_id,
			t.title,
			t.description,
			t.status,
			t.priority,
			t.assignee_id,
			t.due_date,
			t.created_by,
			t.created_at,
			t.updated_at
	`,
		task.ProjectID,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.AssigneeID,
		dueDate,
		taskID,
		workspaceID,
		userID,
	)

	return scanTaskRow(row)
}

func (r *TaskRepository) Delete(
	ctx context.Context,
	userID string,
	workspaceID string,
	taskID string,
) error {
	tag, err := r.DB.Exec(ctx, `
		DELETE FROM tasks t
		WHERE t.id = $1
			AND t.workspace_id = $2
			AND EXISTS (
				SELECT 1
				FROM workspace_members wm
				WHERE wm.workspace_id = t.workspace_id
					AND wm.user_id = $3
					AND (
						wm.role IN ('owner', 'admin')
						OR t.created_by = $3
					)
			)
	`, taskID, workspaceID, userID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func taskDateParam(value *string) (pgtype.Date, error) {
	if value == nil {
		return pgtype.Date{}, nil
	}

	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return pgtype.Date{}, err
	}

	return pgtype.Date{
		Time:  parsed,
		Valid: true,
	}, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(rows pgx.Rows) (models.Task, error) {
	return scanTaskRow(rows)
}

func scanTaskRow(row taskScanner) (models.Task, error) {
	var task models.Task
	var projectID pgtype.UUID
	var assigneeID pgtype.UUID
	var createdBy pgtype.UUID
	var dueDate pgtype.Date

	err := row.Scan(
		&task.ID,
		&task.WorkspaceID,
		&projectID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&assigneeID,
		&dueDate,
		&createdBy,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Task{}, ErrNotFound
		}
		return models.Task{}, err
	}

	task.ProjectID = uuidString(projectID)
	task.AssigneeID = uuidString(assigneeID)
	task.CreatedBy = uuidString(createdBy)

	if dueDate.Valid {
		value := dueDate.Time.Format("2006-01-02")
		task.DueDate = &value
	}

	return task, nil
}

func uuidString(value pgtype.UUID) *string {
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

func (r *TaskRepository) GetWorkspaceRole(
	ctx context.Context,
	userID string,
	workspaceID string,
) (string, error) {
	var role string

	err := r.DB.QueryRow(ctx, `
		SELECT role
		FROM workspace_members
		WHERE user_id = $1 AND workspace_id = $2
	`, userID, workspaceID).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}

	return role, err
}
