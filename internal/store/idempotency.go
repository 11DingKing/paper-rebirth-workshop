package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"time"
)

type IdempotencyStore struct{ DB *DB }

func (s IdempotencyStore) Get(ctx context.Context, key, user string) (domain.IdempotencyRecord, error) {
	var r domain.IdempotencyRecord
	var c string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT key,user_id,request_hash,response,created_at FROM idempotency_keys WHERE key=? AND user_id=?", key, user).Scan(&r.Key, &r.UserID, &r.RequestHash, &r.Response, &c)
	if err == sql.ErrNoRows {
		return r, domain.ErrNotFound
	}
	if err != nil {
		return r, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
	return r, nil
}
func (s IdempotencyStore) PutTx(ctx context.Context, tx *sql.Tx, key, user, hash, response string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO idempotency_keys(key,user_id,request_hash,response,created_at) VALUES(?,?,?,?,?)", key, user, hash, response, time.Now().UTC())
	return err
}
