package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"testing"
	"time"
)

func TestSessionRevocationAndExpiry(t *testing.T) {
	d := testDB(t)
	u, err := (UserStore{DB: d}).Create(context.Background(), "session@example.com", "hash", domain.RoleArtisan)
	if err != nil {
		t.Fatal(err)
	}
	ss := SessionStore{DB: d}
	s, err := ss.Create(context.Background(), u.ID, "token-a", time.Now().UTC().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got, err := ss.ByToken(context.Background(), s.TokenHash)
	if err != nil || got.UserID != u.ID {
		t.Fatalf("session=%+v err=%v", got, err)
	}
	if err = ss.Revoke(context.Background(), s.ID); err != nil {
		t.Fatal(err)
	}
	got, err = ss.ByToken(context.Background(), s.TokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.RevokedAt == nil {
		t.Fatal("revocation missing")
	}
}
func TestIdempotencyConflict(t *testing.T) {
	d := testDB(t)
	u, _ := (UserStore{DB: d}).Create(context.Background(), "idem@example.com", "hash", domain.RoleArtisan)
	s := IdempotencyStore{DB: d}
	if err := d.WithTx(context.Background(), func(tx *sql.Tx) error { return s.PutTx(context.Background(), tx, "k", u.ID, "hash", "response") }); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(context.Background(), "k", u.ID)
	if err != nil || got.Response != "response" {
		t.Fatalf("record=%+v err=%v", got, err)
	}
	err = d.WithTx(context.Background(), func(tx *sql.Tx) error { return s.PutTx(context.Background(), tx, "k", u.ID, "hash", "other") })
	if err == nil {
		t.Fatal("duplicate idempotency accepted")
	}
}
func TestMaterialListLimitAndIsolation(t *testing.T) {
	d := testDB(t)
	ms := MaterialStore{d}
	for i := 0; i < 5; i++ {
		if _, err := ms.Create(context.Background(), string(rune('a'+i)), 10); err != nil {
			t.Fatal(err)
		}
	}
	items, err := ms.List(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("items=%d", len(items))
	}
	items[0].Name = "mutated"
	again, _ := ms.List(context.Background(), 3)
	if again[0].Name == "mutated" {
		t.Fatal("store leaked mutable item")
	}
}
func TestJobListFilterAndSummary(t *testing.T) {
	d := testDB(t)
	u, _ := (UserStore{DB: d}).Create(context.Background(), "list@example.com", "hash", domain.RoleArtisan)
	p, _ := (ProjectStore{d}).Create(context.Background(), u.ID, "List", "description")
	m, _ := (MaterialStore{d}).Create(context.Background(), "paper", 4)
	_ = d.WithTx(context.Background(), func(tx *sql.Tx) error {
		_, e := (JobStore{DB: d}).CreateTx(context.Background(), tx, p.ID, m.ID, time.Now().UTC())
		return e
	})
	jobs, err := (JobStore{DB: d}).List(context.Background(), "received", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("received jobs=%d", len(jobs))
	}
	summary, err := (JobStore{DB: d}).Summary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) == 0 {
		t.Fatal("summary empty")
	}
}
func TestAttemptLifecycle(t *testing.T) {
	d := testDB(t)
	u, _ := (UserStore{DB: d}).Create(context.Background(), "attempt@example.com", "hash", domain.RoleArtisan)
	p, _ := (ProjectStore{d}).Create(context.Background(), u.ID, "Attempt", "description")
	m, _ := (MaterialStore{d}).Create(context.Background(), "paper", 4)
	var job domain.RepairJob
	_ = d.WithTx(context.Background(), func(tx *sql.Tx) error {
		var e error
		job, e = (JobStore{DB: d}).CreateTx(context.Background(), tx, p.ID, m.ID, time.Now().UTC())
		return e
	})
	a := AttemptStore{d}
	if err := a.Schedule(context.Background(), job.ID, time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	items, err := a.Claim(context.Background(), 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
	if err = a.Finish(context.Background(), items[0].ID, 1, "temporary", false); err != nil {
		t.Fatal(err)
	}
	if err = a.Finish(context.Background(), items[0].ID, 2, "permanent", true); err != nil {
		t.Fatal(err)
	}
}
func TestTransactionalHelpers(t *testing.T) {
	d := testDB(t)
	tx := Transactional{d}
	if err := tx.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Scalar(context.Background(), "SELECT COUNT(*) FROM users"); err != nil {
		t.Fatal(err)
	}
	exists, err := tx.Exists(context.Background(), "SELECT COUNT(*) FROM users")
	if err != nil || exists {
		t.Fatalf("exists=%v err=%v", exists, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err = tx.Exec(ctx, func(context.Context, *sql.Tx) error { return nil }); err == nil {
		t.Fatal("cancelled transaction accepted")
	}
}
