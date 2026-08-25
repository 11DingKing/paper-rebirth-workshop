package service

import (
	"context"
	"testing"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func TestFailedQualityKeepsJobPendingAndPersistsInspection(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "待返工纸舟", "需要重新修复")
	m, _ := f.materials.Create(context.Background(), f.curator, "青纸", 2)
	j, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID})
	if err != nil { t.Fatal(err) }
	for _, next := range []domain.JobStatus{domain.JobSorting, domain.JobRepairing, domain.JobQualityPending} {
		if err = f.jobs.Transition(context.Background(), f.curator, j.ID, next, j.Version, "quality"); err != nil { t.Fatal(err) }
		j, _ = f.jobs.Get(context.Background(), j.ID)
	}
	if _, err = f.quality.InspectWithOutcome(context.Background(), f.curator, j.ID, false, "边缘仍有毛刺"); err != nil { t.Fatal(err) }
	got, err := f.jobs.Get(context.Background(), j.ID)
	if err != nil { t.Fatal(err) }
	if got.Status != domain.JobQualityPending { t.Fatalf("failed inspection advanced to %s", got.Status) }
	check, err := f.quality.Checks.Latest(context.Background(), j.ID)
	if err != nil { t.Fatal(err) }
	if check.Passed { t.Fatal("failed inspection recorded as passed") }
}
