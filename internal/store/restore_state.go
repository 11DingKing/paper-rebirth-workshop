package store

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s JobStore) RestoreState(ctx context.Context, jobID string, status domain.JobStatus, actorID string) error {
	if _, err := s.DB.SQL.ExecContext(ctx, "UPDATE repair_jobs SET status=?,version=version+1,updated_at=datetime('now') WHERE id=?", status, jobID); err != nil { return err }
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,result,request_id,created_at) VALUES(lower(hex(randomblob(16))),?,?,?,?,?,?,datetime('now'))", actorID, "repair_job", jobID, "restore", "ok", "restore")
	return err
}

func (s JobStore) RestoreStatus(ctx context.Context, jobID string) (domain.JobStatus, error) {
	var status string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT status FROM repair_jobs WHERE id=?", jobID).Scan(&status)
	return domain.JobStatus(status), err
}
