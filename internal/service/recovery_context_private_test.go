package service

import (
	"context"
	"testing"
	"time"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

func TestCanceledContextPreventsRecoveryEnqueue(t *testing.T) {
	f := newFixture(t)
	r := Recovery{Attempts: store.AttemptStore{DB: f.db}, Audits: f.jobs.Audits}
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "恢复纸舟", "后台提醒")
	m, _ := f.materials.Create(context.Background(), f.curator, "白纸", 1)
	j, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, DueAt: time.Now().Add(time.Hour)})
	if err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = r.EnqueueWithContext(ctx, f.artisan, j.ID, time.Now())
	if err != context.Canceled { t.Fatalf("expected context cancellation, got %v", err) }
}
