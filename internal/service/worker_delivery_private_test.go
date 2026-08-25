package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

func TestFailedDeliveryRemainsRetryable(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "worker纸舟", "异步交付")
	m, _ := f.materials.Create(context.Background(), f.curator, "紫纸", 1)
	j, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, DueAt: time.Now().Add(time.Hour)})
	if err != nil { t.Fatal(err) }
	attempts := store.AttemptStore{DB: f.db}
	if err = attempts.Schedule(context.Background(), j.ID, time.Now().Add(-time.Minute)); err != nil { t.Fatal(err) }
	if _, err = f.db.SQL.ExecContext(context.Background(), "UPDATE job_attempts SET next_attempt_at=datetime('now','-1 minute')"); err != nil { t.Fatal(err) }
	claimed, err := attempts.Claim(context.Background(), 1)
	if err != nil || len(claimed) != 1 { t.Fatalf("claim err=%v count=%d", err, len(claimed)) }
	r := Recovery{Attempts: attempts, Audits: store.AuditStore{DB: f.db}}
	failure := errors.New("temporary delivery outage")
	if err = r.ProcessDelivery(context.Background(), f.artisan, claimed[0].ID, func(context.Context) error { return failure }); !errors.Is(err, failure) { t.Fatalf("delivery err=%v", err) }
	status, err := attempts.Status(context.Background(), claimed[0].ID)
	if err != nil { t.Fatal(err) }
	if status == "done" { t.Fatal("failed delivery was marked done") }
}
