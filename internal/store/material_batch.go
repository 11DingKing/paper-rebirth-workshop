package store

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s MaterialStore) ReserveQuantity(ctx context.Context, materialID string, quantity int) error {
	var available int
	if err := s.DB.SQL.QueryRowContext(ctx, "SELECT available FROM materials WHERE id=?", materialID).Scan(&available); err != nil { return err }
	if available < 1 { return domain.ErrCapacity }
	for i := 0; i < quantity; i++ {
		if _, err := s.DB.SQL.ExecContext(ctx, "UPDATE materials SET available=available-1,reserved=reserved+1,version=version+1 WHERE id=?", materialID); err != nil { return err }
	}
	return nil
}

func (s MaterialStore) AvailableQuantity(ctx context.Context, materialID string) (int, error) {
	var available int
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT available FROM materials WHERE id=?", materialID).Scan(&available)
	return available, err
}
