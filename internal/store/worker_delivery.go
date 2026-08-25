package store

import "context"

func (s AttemptStore) MarkDone(ctx context.Context, attemptID string) error {
	_, err := s.DB.SQL.ExecContext(ctx, "UPDATE job_attempts SET status='done',last_error='' WHERE id=?", attemptID)
	return err
}

func (s AttemptStore) Status(ctx context.Context, attemptID string) (string, error) {
	var status string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT status FROM job_attempts WHERE id=?", attemptID).Scan(&status)
	return status, err
}
