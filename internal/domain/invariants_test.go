package domain

import (
	"testing"
	"time"
)

func TestValidJobInvariant(t *testing.T) {
	now := time.Now().UTC()
	base := RepairJob{ID: "j", ProjectID: "p", MaterialID: "m", CreatedAt: now, DueAt: now.Add(time.Hour)}
	if !ValidJob(base) {
		t.Fatal("valid job rejected")
	}
	for _, mutate := range []func(*RepairJob){func(j *RepairJob) { j.ID = "" }, func(j *RepairJob) { j.ProjectID = "" }, func(j *RepairJob) { j.MaterialID = "" }, func(j *RepairJob) { j.DueAt = now.Add(-time.Hour) }} {
		copy := base
		mutate(&copy)
		if ValidJob(copy) {
			t.Fatalf("invalid job accepted %+v", copy)
		}
	}
}
func TestValidSessionInvariant(t *testing.T) {
	now := time.Now().UTC()
	s := Session{ID: "s", UserID: "u", TokenHash: "t", ExpiresAt: now.Add(time.Hour)}
	if !ValidSession(s, now) {
		t.Fatal("session rejected")
	}
	s.RevokedAt = &now
	if ValidSession(s, now) {
		t.Fatal("revoked accepted")
	}
	s.RevokedAt = nil
	s.ExpiresAt = now.Add(-time.Second)
	if ValidSession(s, now) {
		t.Fatal("expired accepted")
	}
}
func TestValidMaterialInvariant(t *testing.T) {
	m := Material{ID: "m", Available: 2, Reserved: 1}
	if !ValidMaterial(m) {
		t.Fatal("material rejected")
	}
	m.Available = -1
	if ValidMaterial(m) {
		t.Fatal("negative available accepted")
	}
	if RemainingMaterial(m) != 0 {
		t.Fatal("remaining negative")
	}
}
func TestAuditQualityDeliveryInvariant(t *testing.T) {
	a := AuditEvent{ID: "a", EntityType: "job", EntityID: "j", Action: "create", RequestID: "r"}
	if !ValidAudit(a) {
		t.Fatal("audit rejected")
	}
	q := QualityCheck{ID: "q", JobID: "j", InspectorID: "u", Notes: "ok"}
	if !ValidQuality(q) {
		t.Fatal("quality rejected")
	}
	d := Delivery{ID: "d", JobID: "j", Recipient: "阿兰", DeliveredAt: time.Now()}
	if !ValidDelivery(d) {
		t.Fatal("delivery rejected")
	}
}
func TestDueAndEdit(t *testing.T) {
	now := time.Now()
	j := RepairJob{DueAt: now}
	if IsDue(j, now.Add(time.Second)) == false {
		t.Fatal("due not detected")
	}
	p := Project{OwnerID: "owner"}
	if !CanEditProject(p, User{ID: "owner", Role: RoleArtisan}) {
		t.Fatal("owner denied")
	}
	if CanEditProject(p, User{ID: "other", Role: RoleArtisan}) {
		t.Fatal("other allowed")
	}
	if !CanEditProject(p, User{ID: "other", Role: RoleCurator}) {
		t.Fatal("curator denied")
	}
}
