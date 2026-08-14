package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ImpactRepo struct{ Pool *pgxpool.Pool }

func NewImpactRepo(p *pgxpool.Pool) *ImpactRepo { return &ImpactRepo{Pool: p} }

// InsertMany upserts one row per (regulation, area). Duplicates are silently ignored.
// DeleteByRegulation clears areas before re-inserting (e.g. after a regulatory text change).
func (r *ImpactRepo) DeleteByRegulation(ctx context.Context, regID int64) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM impacts WHERE regulation_id=$1`, regID)
	return err
}

func (r *ImpactRepo) InsertMany(ctx context.Context, regID int64, areas []string) error {
	if len(areas) == 0 {
		return nil
	}
	batch := `
		INSERT INTO impacts (regulation_id, area) VALUES ($1, $2)
		ON CONFLICT (regulation_id, area) DO NOTHING`
	for _, a := range areas {
		if a == "" {
			continue
		}
		if _, err := r.Pool.Exec(ctx, batch, regID, a); err != nil {
			return err
		}
	}
	return nil
}
