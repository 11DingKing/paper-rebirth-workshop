package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Transactional struct{ DB *DB }

func (t Transactional) Exec(ctx context.Context, fn func(context.Context, *sql.Tx) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return t.DB.WithTx(ctx, func(tx *sql.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return fmt.Errorf("transaction: %w", err)
		}
		return nil
	})
}
func (t Transactional) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return t.DB.SQL.PingContext(ctx)
}
func (t Transactional) Scalar(ctx context.Context, q string, args ...any) (int, error) {
	var n int
	err := t.DB.SQL.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}
func (t Transactional) Exists(ctx context.Context, q string, args ...any) (bool, error) {
	n, err := t.Scalar(ctx, q, args...)
	return n > 0, err
}
