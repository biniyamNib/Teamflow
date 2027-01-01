package repositories

import (
	"context"
	"errors"
	"time"

	"teamflow-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	DB *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{DB: db}
}

func (r *ProjectRepository) GetWorkspaceRole(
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

func (r *ProjectRepository) List(
	ctx context.Context,
	userID string,
	workspaceID string,
) ([]models.Project, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT
			p.id,
			p.workspace_id,
			p.name,
			p.description,
			p.status,
			p.start_date,
			p.due_date,
			p.created_by,
			p.created_at,
			p.updated_at
		FROM projects p
		INNER JOIN workspace_members wm
			ON wm.workspace_id = p.workspace_id
		WHERE p.workspace_id = $1
			AND wm.user_id = $2
		ORDER BY p.created_at DESC
	`, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]models.Project, 0)

	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func (r *ProjectRepository) Create(
	ctx context.Context,
	userID string,
	workspaceID string,
	project models.Project,
) (models.Project, error) {
	startDate, err := projectDateParam(project.StartDate)
	if err != nil {
		return models.Project{}, err
	}

	dueDate, err := projectDateParam(project.DueDate)
	if err != nil {
		return models.Project{}, err
	}
	row := r.DB.QueryRow(ctx, `
		INSERT INTO projects (
			workspace_id,
			name,
			description,
			status,
			start_date,
			due_date,
			created_by
		)
		SELECT $1, $2, $3, $4, $5, $6, $7
		WHERE EXISTS (
			SELECT 1
			FROM workspace_members
			WHERE workspace_id = $1
				AND user_id = $7
				AND role IN ('owner', 'admin')
		)
		RETURNING
			id,
			workspace_id,
			name,
			description,
			status,
			start_date,
			due_date,
			created_by,
			created_at,
			updated_at
	`,
		workspaceID,
		project.Name,
		project.Description,
		project.Status,
		startDate,
		dueDate,
		userID,
	)

	created, err := scanProjectRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Project{}, ErrNotFound
	}

	return created, err
}

func (r *ProjectRepository) Get(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
) (models.Project, error) {
	row := r.DB.QueryRow(ctx, `
		SELECT
			p.id,
			p.workspace_id,
			p.name,
			p.description,
			p.status,
			p.start_date,
			p.due_date,
			p.created_by,
			p.created_at,
			p.updated_at
		FROM projects p
		INNER JOIN workspace_members wm
			ON wm.workspace_id = p.workspace_id
		WHERE p.id = $1
			AND p.workspace_id = $2
			AND wm.user_id = $3
	`, projectID, workspaceID, userID)

	return scanProjectRow(row)
}

func (r *ProjectRepository) Update(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
	project models.Project,
) (models.Project, error) {
	startDate, err := projectDateParam(project.StartDate)
	if err != nil {
		return models.Project{}, err
	}

	dueDate, err := projectDateParam(project.DueDate)
	if err != nil {
		return models.Project{}, err
	}
	row := r.DB.QueryRow(ctx, `
		UPDATE projects p
		SET
			name = $1,
			description = $2,
			status = $3,
			start_date = $4,
			due_date = $5,
			updated_at = NOW()
		WHERE p.id = $6
			AND p.workspace_id = $7
			AND EXISTS (
				SELECT 1
				FROM workspace_members wm
				WHERE wm.workspace_id = p.workspace_id
					AND wm.user_id = $8
					AND wm.role IN ('owner', 'admin')
			)
		RETURNING
			p.id,
			p.workspace_id,
			p.name,
			p.description,
			p.status,
			p.start_date,
			p.due_date,
			p.created_by,
			p.created_at,
			p.updated_at
	`,
		project.Name,
		project.Description,
		project.Status,
		startDate,
		dueDate,
		projectID,
		workspaceID,
		userID,
	)

	return scanProjectRow(row)
}

func (r *ProjectRepository) Delete(
	ctx context.Context,
	userID string,
	workspaceID string,
	projectID string,
) error {
	tag, err := r.DB.Exec(ctx, `
		DELETE FROM projects p
		WHERE p.id = $1
			AND p.workspace_id = $2
			AND EXISTS (
				SELECT 1
				FROM workspace_members wm
				WHERE wm.workspace_id = p.workspace_id
					AND wm.user_id = $3
					AND wm.role IN ('owner', 'admin')
			)
	`, projectID, workspaceID, userID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

type projectScanner interface {
	Scan(dest ...any) error
}

func scanProject(rows pgx.Rows) (models.Project, error) {
	return scanProjectRow(rows)
}

func scanProjectRow(row projectScanner) (models.Project, error) {
	var project models.Project
	var startDate pgtype.Date
	var dueDate pgtype.Date

	err := row.Scan(
		&project.ID,
		&project.WorkspaceID,
		&project.Name,
		&project.Description,
		&project.Status,
		&startDate,
		&dueDate,
		&project.CreatedBy,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Project{}, ErrNotFound
		}
		return models.Project{}, err
	}

	if startDate.Valid {
		value := startDate.Time.Format("2006-01-02")
		project.StartDate = &value
	}

	if dueDate.Valid {
		value := dueDate.Time.Format("2006-01-02")
		project.DueDate = &value
	}

	return project, nil
}

func projectDateParam(value *string) (pgtype.Date, error) {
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
