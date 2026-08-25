package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type QualityStore struct{ DB *DB }

func (s QualityStore) CreateTx(ctx context.Context, tx *sql.Tx, job, inspector string, passed bool, notes string) (domain.QualityCheck, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := tx.ExecContext(ctx, "INSERT INTO quality_checks(id,job_id,inspector_id,passed,notes,created_at) VALUES(?,?,?,?,?,?)", id, job, inspector, boolInt(passed), notes, now)
	return domain.QualityCheck{ID: id, JobID: job, InspectorID: inspector, Passed: passed, Notes: notes, CreatedAt: now}, err
}
func (s QualityStore) Latest(ctx context.Context, job string) (domain.QualityCheck, error) {
	var q domain.QualityCheck
	var p int
	var c string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,job_id,inspector_id,passed,notes,created_at FROM quality_checks WHERE job_id=? ORDER BY created_at DESC LIMIT 1", job).Scan(&q.ID, &q.JobID, &q.InspectorID, &p, &q.Notes, &c)
	if err == sql.ErrNoRows {
		return q, domain.ErrNotFound
	}
	if err != nil {
		return q, err
	}
	q.Passed = p == 1
	q.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
	return q, nil
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
