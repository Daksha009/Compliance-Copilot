package db

import (
	"context"
	"errors"
	"time"

	"github.com/compliance-copilot/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepo struct{ Pool *pgxpool.Pool }

func NewTaskRepo(p *pgxpool.Pool) *TaskRepo { return &TaskRepo{Pool: p} }

type TaskInput struct {
	Title       string
	Description string
	Owner       string
	Deadline    *time.Time
}

// DeleteNonCompletedForRegulation removes open work items so a new AI pass can replace them.
func (r *TaskRepo) DeleteNonCompletedForRegulation(ctx context.Context, regID int64) error {
	_, err := r.Pool.Exec(ctx, `
		DELETE FROM tasks WHERE regulation_id=$1 AND status IN ('PENDING','IN_PROGRESS')`, regID)
	return err
}

func (r *TaskRepo) InsertMany(ctx context.Context, regID int64, tasks []TaskInput) error {
	for _, t := range tasks {
		_, err := r.Pool.Exec(ctx, `
			INSERT INTO tasks (regulation_id, title, description, owner, deadline, status)
			VALUES ($1,$2,$3,$4,$5,'PENDING')`,
			regID, t.Title, t.Description, t.Owner, t.Deadline)
		if err != nil {
			return err
		}
	}
	return nil
}

// List returns all tasks joined with their parent regulation for the tasks page.
type TaskListItem struct {
	models.Task
	RegulationTitle  string `json:"regulation_title"`
	RegulationSource string `json:"regulation_source"`
	RiskLevel        string `json:"risk_level,omitempty"`
}

func (r *TaskRepo) List(ctx context.Context, status string) ([]TaskListItem, error) {
	q := `
		SELECT t.id, t.regulation_id, t.title, t.description, t.owner, t.deadline, t.status, t.created_at, t.updated_at,
		       r.title, r.source, COALESCE(rk.risk_level,'')
		FROM tasks t
		JOIN regulations r ON r.id = t.regulation_id
		LEFT JOIN risks rk ON rk.regulation_id = r.id
		WHERE ($1 = '' OR t.status = $1)
		ORDER BY
		  CASE t.status WHEN 'PENDING' THEN 1 WHEN 'IN_PROGRESS' THEN 2 ELSE 3 END,
		  t.deadline NULLS LAST,
		  t.id`
	rows, err := r.Pool.Query(ctx, q, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TaskListItem
	for rows.Next() {
		var it TaskListItem
		if err := rows.Scan(&it.ID, &it.RegulationID, &it.Title, &it.Description, &it.Owner, &it.Deadline, &it.Status, &it.CreatedAt, &it.UpdatedAt, &it.RegulationTitle, &it.RegulationSource, &it.RiskLevel); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *TaskRepo) UpdateStatus(ctx context.Context, id int64, status models.TaskStatus) (*models.Task, error) {
	var t models.Task
	err := r.Pool.QueryRow(ctx, `
		UPDATE tasks SET status=$2, updated_at=NOW() WHERE id=$1
		RETURNING id, regulation_id, title, description, owner, deadline, status, created_at, updated_at`,
		id, status).
		Scan(&t.ID, &t.RegulationID, &t.Title, &t.Description, &t.Owner, &t.Deadline, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}
