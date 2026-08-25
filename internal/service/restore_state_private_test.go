package service

import (
	"context"
	"testing"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func TestArchiveRestoreFailureLeavesJobUnchanged(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "归档纸舟", "恢复演练")
	m, _ := f.materials.Create(context.Background(), f.curator, "黑纸", 1)
	j, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID})
	if err != nil { t.Fatal(err) }
	err = f.jobs.RestoreFromArchive(context.Background(), domain.User{ID: "missing-actor", Role: domain.RoleCurator}, j.ID, domain.JobRepairing)
	if err == nil { t.Fatal("expected audit failure for unknown actor") }
	status, err := f.jobs.Jobs.RestoreStatus(context.Background(), j.ID)
	if err != nil { t.Fatal(err) }
	if status != domain.JobReceived { t.Fatalf("restore partially applied: %s", status) }
}
