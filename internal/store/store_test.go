package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}
func seedUser(t *testing.T, d *DB, role domain.Role) domain.User {
	u, err := (UserStore{d}).Create(context.Background(), "u"+string(role)+"@example.com", "hash", role)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
func TestMigrationAndPersistence(t *testing.T) {
	d := testDB(t)
	var n int
	if err := d.SQL.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('users','sessions','projects','materials','repair_jobs','quality_checks','deliveries','audit_events','idempotency_keys','job_attempts')").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 10 {
		t.Fatalf("tables=%d", n)
	}
	u, err := (UserStore{d}).Create(context.Background(), "a@example.com", "hash", domain.RoleArtisan)
	if err != nil {
		t.Fatal(err)
	}
	got, err := (UserStore{d}).ByEmail(context.Background(), u.Email)
	if err != nil || got.ID != u.ID {
		t.Fatalf("user mismatch %v", err)
	}
	if err = Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
}
func TestMaterialReservation(t *testing.T) {
	d := testDB(t)
	m, err := (MaterialStore{d}).Create(context.Background(), "rose", 2)
	if err != nil {
		t.Fatal(err)
	}
	err = d.WithTx(context.Background(), func(tx *sql.Tx) error { return (MaterialStore{d}).ReserveTx(context.Background(), tx, m.ID, 1) })
	if err != nil {
		t.Fatal(err)
	}
	got, _ := (MaterialStore{d}).ByID(context.Background(), m.ID)
	if got.Available != 1 || got.Reserved != 1 {
		t.Fatalf("material=%+v", got)
	}
	err = d.WithTx(context.Background(), func(tx *sql.Tx) error { return (MaterialStore{d}).ReserveTx(context.Background(), tx, m.ID, 2) })
	if err != domain.ErrCapacity {
		t.Fatalf("capacity err=%v", err)
	}
}
func TestProjectAndJobLifecycle(t *testing.T) {
	d := testDB(t)
	u, err := (UserStore{d}).Create(context.Background(), "owner@example.com", "hash", domain.RoleArtisan)
	if err != nil {
		t.Fatal(err)
	}
	p, err := (ProjectStore{d}).Create(context.Background(), u.ID, "New life", "repair old paper")
	if err != nil {
		t.Fatal(err)
	}
	m, _ := (MaterialStore{d}).Create(context.Background(), "blue", 4)
	var j domain.RepairJob
	err = d.WithTx(context.Background(), func(tx *sql.Tx) error {
		if e := (MaterialStore{d}).ReserveTx(context.Background(), tx, m.ID, 1); e != nil {
			return e
		}
		var e error
		j, e = (JobStore{DB: d}).CreateTx(context.Background(), tx, p.ID, m.ID, time.Now().UTC().Add(time.Hour))
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := (JobStore{DB: d}).ByID(context.Background(), j.ID)
	if err != nil || got.Status != domain.JobReceived {
		t.Fatalf("job=%+v err=%v", got, err)
	}
}
func TestOptimisticVersion(t *testing.T) {
	d := testDB(t)
	u, _ := (UserStore{d}).Create(context.Background(), "v@example.com", "h", domain.RoleArtisan)
	p, _ := (ProjectStore{d}).Create(context.Background(), u.ID, "Version", "test")
	m, _ := (MaterialStore{d}).Create(context.Background(), "green", 2)
	var j domain.RepairJob
	_ = d.WithTx(context.Background(), func(tx *sql.Tx) error {
		var e error
		j, e = (JobStore{DB: d}).CreateTx(context.Background(), tx, p.ID, m.ID, time.Now().UTC())
		return e
	})
	if err := (JobStore{DB: d}).Transition(context.Background(), j.ID, domain.JobReceived, domain.JobSorting, 99); err != domain.ErrConflict {
		t.Fatalf("wrong conflict=%v", err)
	}
	if err := (JobStore{DB: d}).Transition(context.Background(), j.ID, domain.JobReceived, domain.JobSorting, 0); err != nil {
		t.Fatal(err)
	}
}
func TestAuditAndRecovery(t *testing.T) {
	d := testDB(t)
	u, _ := (UserStore{d}).Create(context.Background(), "audit@example.com", "h", domain.RoleCurator)
	a := AuditStore{d}
	if err := d.WithTx(context.Background(), func(tx *sql.Tx) error {
		return a.AppendTx(context.Background(), tx, u.ID, "job", "j1", "inspect", "ok", "req")
	}); err != nil {
		t.Fatal(err)
	}
	events, err := a.List(context.Background(), "j1")
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%d err=%v", len(events), err)
	}
	attempt := AttemptStore{d}
	if err = attempt.Schedule(context.Background(), "missing-job", time.Now().UTC().Add(-time.Minute)); err == nil {
		t.Fatal("missing job scheduled")
	}
	pending, _ := attempt.PendingCount(context.Background())
	if pending != 0 {
		t.Fatalf("pending=%d", pending)
	}
}
