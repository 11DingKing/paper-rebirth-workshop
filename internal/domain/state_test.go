package domain

import (
	"testing"
	"time"
)

func TestJobTransitions(t *testing.T) {
	cases := []struct {
		name     string
		from, to JobStatus
		ok       bool
	}{{"receive-sort", JobReceived, JobSorting, true}, {"sort-repair", JobSorting, JobRepairing, true}, {"repair-quality", JobRepairing, JobQualityPending, true}, {"quality-ready", JobQualityPending, JobReady, true}, {"ready-deliver", JobReady, JobDelivered, true}, {"delivered-receive", JobDelivered, JobReceived, false}, {"receive-ready", JobReceived, JobReady, false}, {"empty", JobStatus(""), JobReady, false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransition(tc.from, tc.to); got != tc.ok {
				t.Fatalf("got %v want %v", got, tc.ok)
			}
		})
	}
}
func TestRolePolicy(t *testing.T) {
	for _, role := range []Role{RoleArtisan, RoleCurator} {
		if !ValidateRole(role) {
			t.Fatalf("role %s rejected", role)
		}
	}
	if ValidateRole(Role("visitor")) {
		t.Fatal("visitor accepted")
	}
	if RequireRole(RoleArtisan, RoleArtisan) != nil {
		t.Fatal("artisan denied")
	}
	if RequireRole(RoleArtisan, RoleCurator) == nil {
		t.Fatal("artisan received curator access")
	}
}
func TestDueWindow(t *testing.T) {
	now := timeNow()
	w := DueWindow{Start: now, End: now.Add(time.Hour)}
	if !w.Valid() {
		t.Fatal("valid window rejected")
	}
	if !w.Contains(now.Add(30 * time.Minute)) {
		t.Fatal("inside time rejected")
	}
	if w.Contains(now.Add(2 * time.Hour)) {
		t.Fatal("outside time accepted")
	}
	if (DueWindow{}).Valid() {
		t.Fatal("zero window valid")
	}
}
func timeNow() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
