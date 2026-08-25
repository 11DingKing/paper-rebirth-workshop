package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
	"testing"
	"time"
)

func TestRegisterRejectsBadEmail(t *testing.T) {
	f := newFixture(t)
	for _, email := range []string{"", "bad"} {
		if _, err := f.auth.Register(context.Background(), email, "password1", domain.RoleArtisan); err == nil {
			t.Fatalf("email %q accepted", email)
		}
	}
}
func TestRegisterRejectsShortPassword(t *testing.T) {
	f := newFixture(t)
	if _, err := f.auth.Register(context.Background(), "short@example.com", "short", domain.RoleArtisan); err == nil {
		t.Fatal("short password accepted")
	}
}
func TestRegisterRejectsUnknownRole(t *testing.T) {
	f := newFixture(t)
	if _, err := f.auth.Register(context.Background(), "role@example.com", "password1", domain.Role("visitor")); err != domain.ErrForbidden {
		t.Fatalf("role err=%v", err)
	}
}
func TestLoginUnknownUser(t *testing.T) {
	f := newFixture(t)
	if _, err := f.auth.Login(context.Background(), "missing@example.com", "password1"); err != domain.ErrNotFound {
		t.Fatalf("missing=%v", err)
	}
}
func TestLoginWrongPassword(t *testing.T) {
	f := newFixture(t)
	if _, err := f.auth.Login(context.Background(), "artisan@example.com", "wrongpass"); err != domain.ErrUnauthenticated {
		t.Fatalf("wrong=%v", err)
	}
}
func TestAuthenticateUnknownToken(t *testing.T) {
	f := newFixture(t)
	if _, _, err := f.auth.Authenticate(context.Background(), "unknown"); err != domain.ErrUnauthenticated {
		t.Fatalf("unknown=%v", err)
	}
}
func TestLogoutUnknownToken(t *testing.T) {
	f := newFixture(t)
	if err := f.auth.Logout(context.Background(), "unknown"); err != domain.ErrUnauthenticated {
		t.Fatalf("logout=%v", err)
	}
}
func TestSessionClockBoundary(t *testing.T) {
	f := newFixture(t)
	s, err := f.auth.Login(context.Background(), "artisan@example.com", "password1")
	if err != nil {
		t.Fatal(err)
	}
	f.auth.Clock = clock.Fixed{T: s.ExpiresAt}
	if _, _, err = f.auth.Authenticate(context.Background(), s.TokenHash); err != domain.ErrExpired {
		t.Fatalf("boundary=%v", err)
	}
}
func TestProjectGetMissing(t *testing.T) {
	f := newFixture(t)
	if _, err := f.projects.Get(context.Background(), "missing"); err != domain.ErrNotFound {
		t.Fatalf("missing=%v", err)
	}
}
func TestMaterialCreateValidation(t *testing.T) {
	f := newFixture(t)
	for _, n := range []int{0, -1} {
		if _, err := f.materials.Create(context.Background(), f.curator, "paper", n); err != domain.ErrCapacity {
			t.Fatalf("capacity=%d err=%v", n, err)
		}
	}
}
func TestMaterialListDefaults(t *testing.T) {
	f := newFixture(t)
	if _, err := f.materials.List(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.materials.List(context.Background(), 101); err != nil {
		t.Fatal(err)
	}
}
func TestJobCreateMissingProject(t *testing.T) {
	f := newFixture(t)
	m, _ := f.materials.Create(context.Background(), f.curator, "paper", 1)
	_, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: "missing", MaterialID: m.ID, DueAt: time.Now().Add(time.Hour)})
	if err != domain.ErrNotFound {
		t.Fatalf("missing project=%v", err)
	}
}
func TestJobCreateForbiddenOwner(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.curator.ID, "curator project", "description")
	m, _ := f.materials.Create(context.Background(), f.curator, "paper", 1)
	_, err := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, DueAt: time.Now().Add(time.Hour)})
	if err != domain.ErrForbidden {
		t.Fatalf("owner=%v", err)
	}
}
func TestTransitionInvalid(t *testing.T) {
	f := newFixture(t)
	p, _ := f.projects.Create(context.Background(), f.artisan.ID, "project", "description")
	m, _ := f.materials.Create(context.Background(), f.curator, "paper", 1)
	j, _ := f.jobs.Create(context.Background(), f.artisan, CreateJobInput{ProjectID: p.ID, MaterialID: m.ID, DueAt: time.Now().Add(time.Hour)})
	if err := f.jobs.Transition(context.Background(), f.curator, j.ID, domain.JobReady, j.Version, "req"); err == nil {
		t.Fatal("invalid transition accepted")
	}
}
func TestQualityRequiresPending(t *testing.T) {
	f := newFixture(t)
	if _, err := f.quality.Inspect(context.Background(), f.curator, "missing", true, "ok", "q"); err != domain.ErrNotFound {
		t.Fatalf("quality missing=%v", err)
	}
}
func TestDeliveryRequiresReady(t *testing.T) {
	f := newFixture(t)
	if _, err := f.delivery.Confirm(context.Background(), f.curator, "missing", "recipient", "d"); err != domain.ErrNotFound {
		t.Fatalf("delivery missing=%v", err)
	}
}
func TestRecoveryPermissions(t *testing.T) {
	f := newFixture(t)
	r := Recovery{Attempts: store.AttemptStore{DB: f.db}, Audits: store.AuditStore{DB: f.db}}
	if err := r.Enqueue(context.Background(), domain.User{ID: "x", Role: "guest"}, "job", time.Now()); err != domain.ErrForbidden {
		t.Fatalf("guest=%v", err)
	}
}
