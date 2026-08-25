package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type MaterialStore struct{ DB *DB }

func (s MaterialStore) Create(ctx context.Context, name string, available int) (domain.Material, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := s.DB.SQL.ExecContext(ctx, "INSERT INTO materials(id,name,available,reserved,version,created_at) VALUES(?,?,?,0,0,?)", id, name, available, now)
	return domain.Material{ID: id, Name: name, Available: available, CreatedAt: now}, err
}
func (s MaterialStore) ReserveTx(ctx context.Context, tx *sql.Tx, id string, qty int) error {
	r, err := tx.ExecContext(ctx, "UPDATE materials SET available=available-?,reserved=reserved+?,version=version+1 WHERE id=? AND available>=?", qty, qty, id, qty)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n != 1 {
		return domain.ErrCapacity
	}
	return nil
}
func (s MaterialStore) ByID(ctx context.Context, id string) (domain.Material, error) {
	var m domain.Material
	var created string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,name,available,reserved,version,created_at FROM materials WHERE id=?", id).Scan(&m.ID, &m.Name, &m.Available, &m.Reserved, &m.Version, &created)
	if err == sql.ErrNoRows {
		return m, domain.ErrNotFound
	}
	if err != nil {
		return m, err
	}
	m.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return m, nil
}
func (s MaterialStore) List(ctx context.Context, limit int) ([]domain.Material, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT id,name,available,reserved,version,created_at FROM materials ORDER BY name LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Material{}
	for rows.Next() {
		var m domain.Material
		var c string
		if err := rows.Scan(&m.ID, &m.Name, &m.Available, &m.Reserved, &m.Version, &c); err != nil {
			return nil, err
		}
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
		out = append(out, m)
	}
	return out, rows.Err()
}
