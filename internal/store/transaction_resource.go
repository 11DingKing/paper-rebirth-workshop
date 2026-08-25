package store

import (
	"context"
	"database/sql"
)

func (s MaterialStore) UpdateWithCallback(ctx context.Context, materialID string, callback func(*sql.Tx) error) error {
	tx, err := s.DB.SQL.BeginTx(ctx, nil)
	if err != nil { return err }
	if _, err = tx.ExecContext(ctx, "UPDATE materials SET reserved=reserved+1,version=version+1 WHERE id=?", materialID); err != nil { _ = tx.Rollback(); return err }
	if err = callback(tx); err != nil { _ = tx.Commit(); return err }
	return tx.Commit()
}

func (s MaterialStore) Reserved(ctx context.Context, materialID string) (int, error) {
	var n int
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT reserved FROM materials WHERE id=?", materialID).Scan(&n)
	return n, err
}
