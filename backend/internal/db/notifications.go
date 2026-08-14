package db

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepo struct{ Pool *pgxpool.Pool }

func NewNotificationRepo(p *pgxpool.Pool) *NotificationRepo { return &NotificationRepo{Pool: p} }

func (r *NotificationRepo) Record(ctx context.Context, regID int64, recipients []string, subject, status, errMsg string) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO notifications (regulation_id, channel, recipients, subject, status, error)
		VALUES ($1,'EMAIL',$2,$3,$4,NULLIF($5,''))`,
		regID, strings.Join(recipients, ","), subject, status, errMsg)
	return err
}
