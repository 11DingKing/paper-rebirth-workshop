package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"testing"
	"time"
)

func TestCommandValidatorProject(t *testing.T) {
	v := CommandValidator{}
	if err := v.Project("纸舟", "把旧纸重新修复"); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ title, description string }{{"", "ok"}, {"   ", "ok"}, {"title", ""}}
	for _, tc := range cases {
		if err := v.Project(tc.title, tc.description); err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
}
func TestCommandValidatorJob(t *testing.T) {
	v := CommandValidator{}
	if err := v.Job("p", "m", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := v.Job("", "m", time.Now()); err != domain.ErrNotFound {
		t.Fatalf("project=%v", err)
	}
	if err := v.Job("p", "", time.Now()); err != domain.ErrNotFound {
		t.Fatalf("material=%v", err)
	}
	if err := v.Job("p", "m", time.Now().Add(-time.Hour)); err != domain.ErrConflict {
		t.Fatalf("due=%v", err)
	}
}
func TestCommandValidatorTransition(t *testing.T) {
	v := CommandValidator{}
	for _, tc := range []struct {
		from, to domain.JobStatus
		ok       bool
	}{{domain.JobReceived, domain.JobSorting, true}, {domain.JobReady, domain.JobDelivered, true}, {domain.JobDelivered, domain.JobReady, false}} {
		err := v.Transition(tc.from, tc.to)
		if tc.ok && err != nil {
			t.Fatal(err)
		}
		if !tc.ok && err == nil {
			t.Fatal("invalid transition accepted")
		}
	}
}
func TestCommandValidatorPagination(t *testing.T) {
	v := CommandValidator{}
	for _, tc := range []struct{ l, o, el, eo int }{{0, -1, 20, 0}, {1, 1, 1, 1}, {999, 2, 100, 2}} {
		l, o := v.Pagination(tc.l, tc.o)
		if l != tc.el || o != tc.eo {
			t.Fatalf("got %d,%d", l, o)
		}
	}
}
func TestCommandValidatorContext(t *testing.T) {
	v := CommandValidator{}
	if err := v.Context(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := v.Context(ctx); err != context.Canceled {
		t.Fatalf("ctx=%v", err)
	}
	if err := v.Context(nil); err != domain.ErrConflict {
		t.Fatalf("nil=%v", err)
	}
}
func TestCommandValidatorRoleRecipient(t *testing.T) {
	v := CommandValidator{}
	if err := v.Role(domain.RoleArtisan); err != nil {
		t.Fatal(err)
	}
	if err := v.Role("guest"); err != domain.ErrForbidden {
		t.Fatalf("role=%v", err)
	}
	if err := v.Recipient("收件人"); err != nil {
		t.Fatal(err)
	}
	if err := v.Recipient("x"); err == nil {
		t.Fatal("short recipient")
	}
}
