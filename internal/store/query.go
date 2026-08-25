package store

import (
	"context"
	"database/sql"
	"fmt"
)

type JobSummary struct {
	Status string
	Count  int
}

func (s JobStore) Summary(ctx context.Context) ([]JobSummary, error) {
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT status,COUNT(*) FROM repair_jobs GROUP BY status ORDER BY status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JobSummary{}
	for rows.Next() {
		var x JobSummary
		if err := rows.Scan(&x.Status, &x.Count); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (s JobStore) CountByOwner(ctx context.Context, owner string) (int, error) {
	var n int
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM repair_jobs j JOIN projects p ON p.id=j.project_id WHERE p.owner_id=?", owner).Scan(&n)
	return n, err
}
func (s JobStore) Search(ctx context.Context, term string, limit int) ([]string, error) {
	if limit < 1 {
		limit = 20
	}
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT id FROM repair_jobs j JOIN projects p ON p.id=j.project_id WHERE p.title LIKE ? ORDER BY j.created_at DESC LIMIT ?", fmt.Sprintf("%%%s%%", term), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

var _ *sql.DB
