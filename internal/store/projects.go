package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type ProjectStore struct{ DB *DB }

func (s ProjectStore) Create(ctx context.Context, owner, title, description string) (domain.Project, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO projects(id,title,description,owner_id,status,version,created_at,updated_at) VALUES(?,?,?,?,?,0,?,?)", id, title, description, owner, "draft", now, now)
	return domain.Project{ID: id, OwnerID: owner, Title: title, Description: description, Status: "draft", CreatedAt: now, UpdatedAt: now}, err
}
func (s ProjectStore) ByID(ctx context.Context, id string) (domain.Project, error) {
	var p domain.Project
	var c, u string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,title,description,owner_id,status,version,created_at,updated_at FROM projects WHERE id=?", id).Scan(&p.ID, &p.Title, &p.Description, &p.OwnerID, &p.Status, &p.Version, &c, &u)
	if err == sql.ErrNoRows {
		return p, domain.ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, u)
	return p, nil
}
