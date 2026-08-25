package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"testing"
	"time"
)

func TestReportingEmptyDashboard(t *testing.T) {
	f := newFixture(t)
	r := Reporting{Jobs: store.JobStore{DB: f.db}, Audits: store.AuditStore{DB: f.db}}
	d, err := r.Dashboard(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Total != 0 || len(d.ByStatus) != 0 {
		t.Fatalf("dashboard=%+v", d)
	}
}
func TestReportingOwnerCount(t *testing.T) {
	f := newFixture(t)
	r := Reporting{Jobs: store.JobStore{DB: f.db}, Audits: store.AuditStore{DB: f.db}}
	n, err := r.OwnerCount(context.Background(), f.artisan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("count=%d", n)
	}
}
func TestRecoveryQueue(t *testing.T) {
	f := newFixture(t)
	r := Recovery{Attempts: store.AttemptStore{DB: f.db}, Audits: store.AuditStore{DB: f.db}}
	if err := r.Enqueue(context.Background(), f.artisan, "missing", time.Now()); err == nil {
		t.Fatal("missing job queued")
	}
	if n, err := r.Pending(context.Background()); err != nil || n != 0 {
		t.Fatalf("pending=%d err=%v", n, err)
	}
	if err := r.Retry(context.Background(), "missing", 0, domain.ErrConflict, false); err == nil {
		t.Fatal("zero retry accepted")
	}
}
