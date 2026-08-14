package db

import (
	"context"

	"github.com/compliance-copilot/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RiskRepo struct{ Pool *pgxpool.Pool }

func NewRiskRepo(p *pgxpool.Pool) *RiskRepo { return &RiskRepo{Pool: p} }

func (r *RiskRepo) Upsert(ctx context.Context, regID int64, level models.RiskLevel, score, impact, urgency, penalty int, rationale string) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO risks (regulation_id, risk_level, risk_score, impact_factor, urgency_factor, penalty_factor, rationale)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (regulation_id) DO UPDATE
		SET risk_level=EXCLUDED.risk_level,
		    risk_score=EXCLUDED.risk_score,
		    impact_factor=EXCLUDED.impact_factor,
		    urgency_factor=EXCLUDED.urgency_factor,
		    penalty_factor=EXCLUDED.penalty_factor,
		    rationale=EXCLUDED.rationale`,
		regID, level, score, impact, urgency, penalty, rationale,
	)
	return err
}
