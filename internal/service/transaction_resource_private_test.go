package service

import (
	"context"
	"errors"
	"testing"
)

func TestReservationCallbackFailureRollsBackResource(t *testing.T) {
	f := newFixture(t)
	m, err := f.materials.Create(context.Background(), f.curator, "资源纸", 1)
	if err != nil { t.Fatal(err) }
	failure := errors.New("downstream rejected")
	err = f.materials.ReserveWithCallback(context.Background(), f.artisan, m.ID, func() error { return failure })
	if !errors.Is(err, failure) { t.Fatalf("callback err=%v", err) }
	reserved, err := f.materials.Store.Reserved(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if reserved != 0 { t.Fatalf("resource remained reserved: %d", reserved) }
}
