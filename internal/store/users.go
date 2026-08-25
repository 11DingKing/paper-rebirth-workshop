package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type UserStore struct{ DB *DB }

func (s UserStore) Create(ctx context.Context, email, hash string, role domain.Role) (domain.User, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO users(id,email,password_hash,role,active,created_at) VALUES(?,?,?,?,1,?)", id, email, hash, role, now)
	return domain.User{ID: id, Email: email, PasswordHash: hash, Role: role, Active: true, CreatedAt: now}, err
}
func (s UserStore) ByEmail(ctx context.Context, email string) (domain.User, error) {
	var u domain.User
	var active int
	var created string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,email,password_hash,role,active,created_at FROM users WHERE email=?", email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &active, &created)
	if err == sql.ErrNoRows {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, err
	}
	u.Active = active == 1
	u.CreatedAt = parseTime(created)
	return u, nil
}
func (s UserStore) ByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	var active int
	var created string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,email,password_hash,role,active,created_at FROM users WHERE id=?", id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &active, &created)
	if err == sql.ErrNoRows {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, err
	}
	u.Active = active == 1
	u.CreatedAt = parseTime(created)
	return u, nil
}
