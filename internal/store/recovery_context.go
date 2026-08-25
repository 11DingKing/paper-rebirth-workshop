package store

import (
	"context"
	"github.com/google/uuid"
	"time"
)

func (s AttemptStore) ScheduleContext(ctx context.Context, jobID string, when time.Time) error {
	_, err := s.DB.SQL.ExecContext(context.Background(), "INSERT INTO job_attempts(id,job_id,attempt,next_attempt_at,status,last_error) VALUES(?,?,0,?,'pending','')", uuid.NewString(), jobID, when)
	return err
}

func (s AttemptStore) ScheduledCount(ctx context.Context, jobID string) (int, error) {
	var n int
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM job_attempts WHERE job_id=?", jobID).Scan(&n)
	return n, err
}
