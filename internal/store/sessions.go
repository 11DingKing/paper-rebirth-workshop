package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type SessionStore struct{ DB *DB }

func (s SessionStore) Create(ctx context.Context, userID, token string, expires time.Time) (domain.Session, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES(?,?,?,?,?)", id, userID, token, expires, now)
	return domain.Session{ID: id, UserID: userID, TokenHash: token, ExpiresAt: expires}, err
}
func (s SessionStore) ByToken(ctx context.Context, token string) (domain.Session, error) {
	var x domain.Session
	var exp, created string
	var revoked sql.NullString
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,user_id,token_hash,expires_at,revoked_at,created_at FROM sessions WHERE token_hash=?", token).Scan(&x.ID, &x.UserID, &x.TokenHash, &exp, &revoked, &created)
	if err == sql.ErrNoRows {
		return x, domain.ErrUnauthenticated
	}
	if err != nil {
		return x, err
	}
	x.ExpiresAt = parseTime(exp)
	if revoked.Valid {
		t := parseTime(revoked.String)
		x.RevokedAt = &t
	}
	return x, nil
}
func (s SessionStore) Revoke(ctx context.Context, id string) error {
	_, err := s.DB.SQL.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE id=? AND revoked_at IS NULL", time.Now().UTC(), id)
	return err
}
