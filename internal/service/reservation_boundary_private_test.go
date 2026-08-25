package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"testing"
)

func TestReserveForRepairRollsBackMaterialWhenProjectInsertFails(t *testing.T) {
	f := newFixture(t)
	m, err := f.materials.Create(context.Background(), f.curator, "玫红纸", 1)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.materials.ReserveForRepair(context.Background(), domain.User{ID: f.artisan.ID, Role: domain.RoleArtisan}, "missing-project", m.ID)
	if err == nil {
		t.Fatal("expected project failure")
	}
	got, err := f.materials.Store.ByID(context.Background(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Available != 1 || got.Reserved != 0 {
		t.Fatalf("material leaked after failed reservation: %+v", got)
	}
}
