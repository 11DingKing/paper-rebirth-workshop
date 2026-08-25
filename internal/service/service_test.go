package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
	"path/filepath"
	"testing"
	"time"
)

type fixture struct {
	db        *store.DB
	auth      Auth
	projects  Projects
	jobs      Jobs
	quality   Quality
	delivery  Delivery
	materials Materials
	artisan   domain.User
	curator   domain.User
}

func newFixture(t *testing.T) fixture {
	d, e := store.Open(context.Background(), filepath.Join(t.TempDir(), "svc.db"))
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Migrate(context.Background(), d); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close() })
	a := Auth{Users: store.UserStore{DB: d}, Sessions: store.SessionStore{DB: d}, Clock: clock.Fixed{T: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, Secret: "fixture"}
	au, e := a.Register(context.Background(), "artisan@example.com", "password1", domain.RoleArtisan)
	if e != nil {
		t.Fatal(e)
	}
	cu, e := a.Register(context.Background(), "curator@example.com", "password2", domain.RoleCurator)
	if e != nil {
		t.Fatal(e)
	}
	return fixture{db: d, auth: a, projects: Projects{Store: store.ProjectStore{DB: d}}, jobs: Jobs{DB: d, Jobs: store.JobStore{DB: d}, Projects: store.ProjectStore{DB: d}, Materials: store.MaterialStore{DB: d}, Audits: store.AuditStore{DB: d}, Idempotency: store.IdempotencyStore{DB: d}}, quality: Quality{DB: d, Jobs: store.JobStore{DB: d}, Checks: store.QualityStore{DB: d}, Audits: store.AuditStore{DB: d}}, delivery: Delivery{DB: d, Jobs: store.JobStore{DB: d}, Checks: store.QualityStore{DB: d}, Deliveries: store.DeliveryStore{DB: d}, Audits: store.AuditStore{DB: d}}, materials: Materials{Store: store.MaterialStore{DB: d}}, artisan: au, curator: cu}
}
func TestAuthLifecycle(t *testing.T) {
	f := newFixture(t)
	s, e := f.auth.Login(context.Background(), "artisan@example.com", "password1")
	if e != nil {
		t.Fatal(e)
	}
	u, _, e := f.auth.Authenticate(context.Background(), s.TokenHash)
	if e != nil || u.Role != domain.RoleArtisan {
		t.Fatalf("auth %v", e)
	}
	if e = f.auth.Logout(context.Background(), s.TokenHash); e != nil {
		t.Fatal(e)
	}
	if _, _, e = f.auth.Authenticate(context.Background(), s.TokenHash); e != domain.ErrUnauthenticated {
		t.Fatalf("revoked err=%v", e)
	}
}
func TestAuthExpiry(t *testing.T) {
	d := newFixture(t)
	d.auth.Clock = clock.Fixed{T: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	s, e := d.auth.Login(context.Background(), "artisan@example.com", "password1")
	if e != nil {
		t.Fatal(e)
	}
	d.auth.Clock = clock.Fixed{T: s.ExpiresAt.Add(time.Second)}
	if _, _, e = d.auth.Authenticate(context.Background(), s.TokenHash); e != domain.ErrExpired {
		t.Fatalf("expiry=%v", e)
	}
}
func TestProjectCreationRules(t *testing.T) {
	f := newFixture(t)
	p, e := f.projects.Create(context.Background(), f.artisan.ID, "纸舟", "把旧纸修成新生礼物")
	if e != nil || p.OwnerID != f.artisan.ID {
		t.Fatalf("project %v", e)
	}
	if _, e = f.projects.Create(context.Background(), f.artisan.ID, "", ""); e == nil {
		t.Fatal("empty project accepted")
	}
}
func TestJobCreateIdempotency(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "纸舟", "说明")
	m, _ := f.materials.Create(context.Background(), f.curator, "靛蓝", 2)
	in := CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, IdempotencyKey: "key-1", DueAt: time.Now().UTC().Add(time.Hour)}
	j, e := f.jobs.Create(context.Background(), f.artisan, in)
	if e != nil {
		t.Fatal(e)
	}
	same, e := f.jobs.Create(context.Background(), f.artisan, in)
	if e != nil || same.ID != j.ID {
		t.Fatalf("idempotency %v", e)
	}
	mat, _ := f.materials.Store.ByID(context.Background(), m.ID)
	if mat.Available != 1 {
		t.Fatalf("available=%d", mat.Available)
	}
}
func TestJobLifecycle(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "生命周期", "多步骤")
	m, _ := f.materials.Create(context.Background(), f.curator, "红纸", 2)
	j, e := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, DueAt: time.Now().UTC().Add(time.Hour)})
	if e != nil {
		t.Fatal(e)
	}
	for _, to := range []domain.JobStatus{domain.JobSorting, domain.JobRepairing, domain.JobQualityPending} {
		if e = f.jobs.Transition(context.Background(), f.curator, j.ID, to, j.Version, "r"); e != nil {
			t.Fatal(e)
		}
		j, _ = f.jobs.Get(context.Background(), j.ID)
	}
	if _, e = f.quality.Inspect(context.Background(), f.curator, j.ID, true, "边缘完整", "q"); e != nil {
		t.Fatal(e)
	}
	j, _ = f.jobs.Get(context.Background(), j.ID)
	if j.Status != domain.JobReady {
		t.Fatalf("status=%s", j.Status)
	}
	if _, e = f.delivery.Confirm(context.Background(), f.curator, j.ID, "阿兰", "d"); e != nil {
		t.Fatal(e)
	}
}
func TestForbiddenRoles(t *testing.T) {
	f := newFixture(t)
	if _, e := f.materials.Create(context.Background(), f.artisan, "x", 1); e != domain.ErrForbidden {
		t.Fatalf("material=%v", e)
	}
	if _, e := f.quality.Inspect(context.Background(), f.artisan, "missing", true, "", "q"); e != domain.ErrForbidden {
		t.Fatalf("quality=%v", e)
	}
}
func TestContextCancellation(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := f.materials.List(ctx, 10); e == nil {
		t.Fatal("cancel ignored")
	}
}
