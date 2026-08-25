package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type DeliveryStore struct{ DB *DB }

func (s DeliveryStore) CreateTx(ctx context.Context, tx *sql.Tx, job, recipient, by string) (domain.Delivery, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := tx.ExecContext(ctx, "INSERT INTO deliveries(id,job_id,recipient,delivered_at,confirmed_by) VALUES(?,?,?,?,?)", id, job, recipient, now, by)
	return domain.Delivery{ID: id, JobID: job, Recipient: recipient, DeliveredAt: now, ConfirmedBy: by}, err
}
