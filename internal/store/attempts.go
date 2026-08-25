package store

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"time"
)

type Attempt struct {
	ID, JobID, Status, LastError string
	Number                       int
	Next                         time.Time
}
type AttemptStore struct{ DB *DB }

func (s AttemptStore) Schedule(ctx context.Context, job string, when time.Time) error {
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO job_attempts(id,job_id,attempt,next_attempt_at,status,last_error) VALUES(?,?,0,?,'pending','')", uuid.NewString(), job, when)
	return err
}
func (s AttemptStore) Claim(ctx context.Context, limit int) ([]Attempt, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT id,job_id,attempt,next_attempt_at,status,last_error FROM job_attempts WHERE status='pending' AND next_attempt_at<=datetime('now') ORDER BY next_attempt_at LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		var a Attempt
		var n string
		if err := rows.Scan(&a.ID, &a.JobID, &a.Number, &n, &a.Status, &a.LastError); err != nil {
			return nil, err
		}
		a.Next, _ = time.Parse(time.RFC3339Nano, n)
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s AttemptStore) Finish(ctx context.Context, id string, number int, errText string, permanent bool) error {
	status := "pending"
	if permanent {
		status = "failed"
	}
	next := time.Now().UTC().Add(time.Duration(number*number) * time.Second)
	_, err := s.DB.SQL.ExecContext(ctx, "UPDATE job_attempts SET attempt=?,status=?,last_error=?,next_attempt_at=? WHERE id=?", number, status, errText, next, id)
	return err
}
func (s AttemptStore) PendingCount(ctx context.Context) (int, error) {
	var n int
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM job_attempts WHERE status='pending'").Scan(&n)
	return n, err
}

var _ *sql.DB
