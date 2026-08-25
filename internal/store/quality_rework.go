package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s JobStore) SetQualityResult(ctx context.Context, tx *sql.Tx, jobID string, passed bool, version int64) error {
	next := domain.JobReady
	result, err := tx.ExecContext(ctx, "UPDATE repair_jobs SET status=?,version=version+1,updated_at=datetime('now') WHERE id=? AND version=?", next, jobID, version)
	if err != nil { return err }
	if n, _ := result.RowsAffected(); n != 1 { return domain.ErrConflict }
	return nil
}

func (s JobStore) QualityStatus(ctx context.Context, jobID string) (domain.JobStatus, error) {
	var status string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT status FROM repair_jobs WHERE id=?", jobID).Scan(&status)
	return domain.JobStatus(status), err
}
