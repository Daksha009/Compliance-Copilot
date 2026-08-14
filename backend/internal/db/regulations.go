package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/compliance-copilot/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegulationRepo struct {
	Pool *pgxpool.Pool
}

func NewRegulationRepo(p *pgxpool.Pool) *RegulationRepo { return &RegulationRepo{Pool: p} }

// ExistsByHash is the change-detection primitive. One indexed lookup.
func (r *RegulationRepo) ExistsByHash(ctx context.Context, hash string) (bool, error) {
	var x int
	err := r.Pool.QueryRow(ctx, `SELECT 1 FROM regulations WHERE source_hash=$1`, hash).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Insert creates a regulation row and returns the generated ID.
func (r *RegulationRepo) Insert(ctx context.Context, reg *models.Regulation) (int64, error) {
	var id int64
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO regulations (source, title, url, source_hash, stable_key, content_hash, published_date, summary, raw_excerpt, ai_processed)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id`,
		reg.Source, reg.Title, reg.URL, reg.SourceHash, nullIfEmpty(reg.StableKey), reg.ContentHash,
		reg.PublishedDate, reg.Summary, reg.RawExcerpt, reg.AIProcessed,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert regulation: %w", err)
	}
	return id, nil
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// GetByStableKey returns the stored row for a logical circular (same URL).
func (r *RegulationRepo) GetByStableKey(ctx context.Context, stableKey string) (*models.Regulation, error) {
	var reg models.Regulation
	err := r.Pool.QueryRow(ctx, `
		SELECT id, source, title, url, source_hash, COALESCE(stable_key,''), content_hash, published_date, summary, COALESCE(raw_excerpt,''), ai_processed, created_at, updated_at
		FROM regulations WHERE stable_key=$1`, stableKey).
		Scan(&reg.ID, &reg.Source, &reg.Title, &reg.URL, &reg.SourceHash, &reg.StableKey, &reg.ContentHash,
			&reg.PublishedDate, &reg.Summary, &reg.RawExcerpt, &reg.AIProcessed, &reg.CreatedAt, &reg.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &reg, nil
}

// UpdateIngest overwrites mutable fields after a new scrape (including content change).
func (r *RegulationRepo) UpdateIngest(ctx context.Context, id int64, reg *models.Regulation) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE regulations SET
			title=$2, url=$3, source_hash=$4, content_hash=$5, published_date=$6,
			raw_excerpt=$7, updated_at=NOW()
		WHERE id=$1`,
		id, reg.Title, reg.URL, reg.SourceHash, reg.ContentHash, reg.PublishedDate, reg.RawExcerpt)
	return err
}

func (r *RegulationRepo) MarkProcessed(ctx context.Context, id int64, summary string) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE regulations SET ai_processed=TRUE, summary=$2, updated_at=NOW() WHERE id=$1`, id, summary)
	return err
}

// List returns paginated regulations joined with their risk row (if any)
// and a comma-joined list of affected areas for quick rendering.
func (r *RegulationRepo) List(ctx context.Context, limit, offset int, source string) ([]ListItem, error) {
	q := `
		SELECT r.id, r.source, r.title, r.url, r.published_date, r.summary, r.created_at,
		       rk.risk_level, rk.risk_score,
		       COALESCE(STRING_AGG(DISTINCT i.area, ','), '') AS areas
		FROM regulations r
		LEFT JOIN risks  rk ON rk.regulation_id = r.id
		LEFT JOIN impacts i  ON i.regulation_id = r.id
		WHERE ($3 = '' OR r.source = $3)
		GROUP BY r.id, rk.risk_level, rk.risk_score
		ORDER BY r.created_at DESC
		LIMIT $1 OFFSET $2`
	rows, err := r.Pool.Query(ctx, q, limit, offset, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ListItem
	for rows.Next() {
		var it ListItem
		var published *time.Time
		var level *string
		var score *int
		var areas string
		if err := rows.Scan(&it.ID, &it.Source, &it.Title, &it.URL, &published, &it.Summary, &it.CreatedAt, &level, &score, &areas); err != nil {
			return nil, err
		}
		it.PublishedDate = published
		if level != nil {
			it.RiskLevel = *level
		}
		if score != nil {
			it.RiskScore = *score
		}
		if areas != "" {
			it.AffectedAreas = splitCSV(areas)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// GetDetail hydrates the composite detail DTO in 3 queries.
func (r *RegulationRepo) GetDetail(ctx context.Context, id int64) (*models.RegulationDetail, error) {
	var d models.RegulationDetail
	err := r.Pool.QueryRow(ctx, `
		SELECT id, source, title, url, source_hash, COALESCE(stable_key,''), content_hash, published_date, summary, raw_excerpt, ai_processed, created_at, updated_at
		FROM regulations WHERE id=$1`, id).
		Scan(&d.ID, &d.Source, &d.Title, &d.URL, &d.SourceHash, &d.StableKey, &d.ContentHash, &d.PublishedDate, &d.Summary, &d.RawExcerpt, &d.AIProcessed, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, `SELECT area FROM impacts WHERE regulation_id=$1 ORDER BY area`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			rows.Close()
			return nil, err
		}
		d.AffectedAreas = append(d.AffectedAreas, a)
	}
	rows.Close()

	var risk models.Risk
	err = r.Pool.QueryRow(ctx, `
		SELECT id, regulation_id, risk_level, risk_score, impact_factor, urgency_factor, penalty_factor, rationale, created_at
		FROM risks WHERE regulation_id=$1`, id).
		Scan(&risk.ID, &risk.RegulationID, &risk.Level, &risk.Score, &risk.ImpactFactor, &risk.UrgencyFactor, &risk.PenaltyFactor, &risk.Rationale, &risk.CreatedAt)
	if err == nil {
		d.Risk = &risk
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	tRows, err := r.Pool.Query(ctx, `
		SELECT id, regulation_id, title, description, owner, deadline, status, created_at, updated_at
		FROM tasks WHERE regulation_id=$1 ORDER BY deadline NULLS LAST, id`, id)
	if err != nil {
		return nil, err
	}
	defer tRows.Close()
	for tRows.Next() {
		var t models.Task
		if err := tRows.Scan(&t.ID, &t.RegulationID, &t.Title, &t.Description, &t.Owner, &t.Deadline, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		d.Tasks = append(d.Tasks, t)
	}

	if d.AffectedAreas == nil {
		d.AffectedAreas = []string{}
	}
	if d.Tasks == nil {
		d.Tasks = []models.Task{}
	}
	return &d, nil
}

// TopRisks returns the N highest-scoring regulations — powers the heatmap.
func (r *RegulationRepo) TopRisks(ctx context.Context, limit int) ([]ListItem, error) {
	q := `
		SELECT r.id, r.source, r.title, r.url, r.published_date, r.summary, r.created_at,
		       rk.risk_level, rk.risk_score,
		       COALESCE(STRING_AGG(DISTINCT i.area, ','), '') AS areas
		FROM regulations r
		JOIN risks rk ON rk.regulation_id = r.id
		LEFT JOIN impacts i ON i.regulation_id = r.id
		GROUP BY r.id, rk.risk_level, rk.risk_score
		ORDER BY rk.risk_score DESC, r.created_at DESC
		LIMIT $1`
	rows, err := r.Pool.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ListItem
	for rows.Next() {
		var it ListItem
		var published *time.Time
		var level string
		var score int
		var areas string
		if err := rows.Scan(&it.ID, &it.Source, &it.Title, &it.URL, &published, &it.Summary, &it.CreatedAt, &level, &score, &areas); err != nil {
			return nil, err
		}
		it.PublishedDate = published
		it.RiskLevel = level
		it.RiskScore = score
		if areas != "" {
			it.AffectedAreas = splitCSV(areas)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Stats powers the dashboard KPIs.
type Stats struct {
	TotalRegulations int            `json:"total_regulations"`
	HighRiskCount    int            `json:"high_risk_count"`
	OpenTasks        int            `json:"open_tasks"`
	CompletedTasks   int            `json:"completed_tasks"`
	BySource         map[string]int `json:"by_source"`
	ByRisk           map[string]int `json:"by_risk"`
}

func (r *RegulationRepo) Stats(ctx context.Context) (*Stats, error) {
	s := &Stats{BySource: map[string]int{}, ByRisk: map[string]int{}}
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM regulations`).Scan(&s.TotalRegulations); err != nil {
		return nil, err
	}
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM risks WHERE risk_level='HIGH'`).Scan(&s.HighRiskCount); err != nil {
		return nil, err
	}
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status IN ('PENDING','IN_PROGRESS')`).Scan(&s.OpenTasks); err != nil {
		return nil, err
	}
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status='COMPLETED'`).Scan(&s.CompletedTasks); err != nil {
		return nil, err
	}
	rows, err := r.Pool.Query(ctx, `SELECT source, COUNT(*) FROM regulations GROUP BY source`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k string
		var v int
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return nil, err
		}
		s.BySource[k] = v
	}
	rows.Close()

	rows, err = r.Pool.Query(ctx, `SELECT risk_level, COUNT(*) FROM risks GROUP BY risk_level`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v int
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		s.ByRisk[k] = v
	}
	return s, nil
}

// ListItem is the flattened DTO for list endpoints.
type ListItem struct {
	ID            int64      `json:"id"`
	Source        string     `json:"source"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	PublishedDate *time.Time `json:"published_date,omitempty"`
	Summary       string     `json:"summary"`
	CreatedAt     time.Time  `json:"created_at"`
	RiskLevel     string     `json:"risk_level,omitempty"`
	RiskScore     int        `json:"risk_score,omitempty"`
	AffectedAreas []string   `json:"affected_areas,omitempty"`
}

var ErrNotFound = errors.New("not found")

func splitCSV(s string) []string {
	out := []string{}
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
