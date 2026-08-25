package worker

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"log/slog"
	"time"
)

type Worker struct {
	DB    *store.DB
	Every time.Duration
	Log   *slog.Logger
	stop  chan struct{}
	done  chan struct{}
}

func New(db *store.DB, every time.Duration, log *slog.Logger) *Worker {
	return &Worker{DB: db, Every: every, Log: log, stop: make(chan struct{}), done: make(chan struct{})}
}
func (w *Worker) Start(ctx context.Context) {
	go func() {
		defer close(w.done)
		ticker := time.NewTicker(w.Every)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-w.stop:
				return
			case <-ticker.C:
				w.process(ctx)
			}
		}
	}()
}
func (w *Worker) Stop() { close(w.stop); <-w.done }
func (w *Worker) process(ctx context.Context) {
	rows, err := w.DB.SQL.QueryContext(ctx, "SELECT id,job_id,attempt FROM job_attempts WHERE status='pending' AND next_attempt_at<=datetime('now') ORDER BY next_attempt_at LIMIT 20")
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, job string
		var attempt int
		if rows.Scan(&id, &job, &attempt) != nil {
			continue
		}
		_, _ = w.DB.SQL.ExecContext(ctx, "UPDATE job_attempts SET attempt=attempt+1,status=?,last_error=? WHERE id=?", "done", "processed", id)
		if w.Log != nil {
			w.Log.Info("worker_processed", "job_id", job, "attempt", attempt+1)
		}
	}
}
