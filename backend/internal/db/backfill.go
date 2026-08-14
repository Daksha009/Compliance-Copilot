package db

import (
	"context"
	"fmt"

	"github.com/compliance-copilot/backend/internal/regkeys"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BackfillRegulationKeys fills stable_key and content_hash for rows created before
// migration 002. Safe to run multiple times.
func BackfillRegulationKeys(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, `
		SELECT id, source, url, title, COALESCE(raw_excerpt, '')
		FROM regulations
		WHERE stable_key IS NULL OR stable_key = ''`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var source, url, title, excerpt string
		if err := rows.Scan(&id, &source, &url, &title, &excerpt); err != nil {
			return err
		}
		sk := regkeys.StableKey(source, url)
		ch := regkeys.ContentHash(title, excerpt)
		if _, err := pool.Exec(ctx, `
			UPDATE regulations SET stable_key=$2, content_hash=$3 WHERE id=$1`,
			id, sk, ch); err != nil {
			return fmt.Errorf("backfill id %d: %w", id, err)
		}
	}
	return rows.Err()
}
