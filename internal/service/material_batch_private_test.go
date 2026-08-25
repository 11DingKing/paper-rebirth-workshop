package service

import (
	"context"
	"testing"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func TestReservationRejectsQuantityAboveAvailableWithoutOverselling(t *testing.T) {
	f := newFixture(t)
	m, err := f.materials.Create(context.Background(), f.curator, "唯一的金纸", 1)
	if err != nil { t.Fatal(err) }
	err = f.materials.ReserveQuantityForRepair(context.Background(), domain.User{ID: f.artisan.ID, Role: domain.RoleArtisan}, m.ID, 2)
	if err != domain.ErrCapacity { t.Fatalf("expected capacity error, got %v", err) }
	available, err := f.materials.Store.AvailableQuantity(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if available != 1 { t.Fatalf("material was oversold, available=%d", available) }
}
