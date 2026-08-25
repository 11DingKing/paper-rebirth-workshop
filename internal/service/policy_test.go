package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"testing"
	"time"
)

func TestPolicyProject(t *testing.T) {
	p := Policy{Projects: store.ProjectStore{}}
	u := domain.User{ID: "u", Role: domain.RoleArtisan}
	if err := p.CanCreateProject(context.Background(), u, "纸舟", "描述"); err != nil {
		t.Fatal(err)
	}
	if err := p.CanCreateProject(context.Background(), u, "   ", "描述"); err == nil {
		t.Fatal("blank title accepted")
	}
	if err := p.CanCreateProject(context.Background(), u, "标题", ""); err == nil {
		t.Fatal("blank description accepted")
	}
}
func TestPolicySchedule(t *testing.T) {
	p := Policy{}
	u := domain.User{Role: domain.RoleCurator}
	if err := p.CanSchedule(context.Background(), u, time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := p.CanSchedule(context.Background(), u, time.Now().UTC().Add(-time.Hour)); err == nil {
		t.Fatal("past due accepted")
	}
	if err := p.CanSchedule(context.Background(), domain.User{Role: "guest"}, time.Now().Add(time.Hour)); err != domain.ErrForbidden {
		t.Fatalf("role=%v", err)
	}
}
func TestPolicyDeliveryAndInspection(t *testing.T) {
	p := Policy{}
	u := domain.User{Role: domain.RoleCurator}
	if err := p.CanDeliver(context.Background(), u, "收件人"); err != nil {
		t.Fatal(err)
	}
	if err := p.CanDeliver(context.Background(), u, "x"); err == nil {
		t.Fatal("short recipient accepted")
	}
	if err := p.CanInspect(context.Background(), u, "边缘完整"); err != nil {
		t.Fatal(err)
	}
	if err := p.CanInspect(context.Background(), domain.User{Role: domain.RoleArtisan}, "ok"); err != domain.ErrForbidden {
		t.Fatalf("artisan inspect=%v", err)
	}
}
