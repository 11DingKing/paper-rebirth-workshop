package service

import (
	"context"
	"testing"
	"github.com/11DingKing/paper-rebirth-workshop/internal/observability"
)

func TestActionAuditRetainsRequestIDAcrossServiceAndStore(t *testing.T) {
	f := newFixture(t)
	ctx := observability.WithRequestID(context.Background(), "request-paper-9")
	r := Reporting{Jobs: f.jobs.Jobs, Audits: f.jobs.Audits}
	if err := r.RecordAction(ctx, f.artisan, "job-9", "inspect"); err != nil { t.Fatal(err) }
	events, err := r.AuditEvents(ctx, "job-9")
	if err != nil { t.Fatal(err) }
	if len(events) != 1 || events[0].RequestID != "request-paper-9" { t.Fatalf("request id lost: %+v", events) }
}
