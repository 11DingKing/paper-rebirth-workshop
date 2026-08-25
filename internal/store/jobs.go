package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type JobStore struct {
	DB        *DB
	Materials MaterialStore
}

func (s JobStore) CreateTx(ctx context.Context, tx *sql.Tx, projectID, materialID string, due time.Time) (domain.RepairJob, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "INSERT INTO repair_jobs(id,project_id,material_id,status,due_at,version,created_at,updated_at) VALUES(?,?,?,?,?,0,?,?)", id, projectID, materialID, domain.JobReceived, due, now, now); err != nil {
		return domain.RepairJob{}, err
	}
	return domain.RepairJob{ID: id, ProjectID: projectID, MaterialID: materialID, Status: domain.JobReceived, DueAt: due, CreatedAt: now, UpdatedAt: now}, nil
}
func (s JobStore) ByID(ctx context.Context, id string) (domain.RepairJob, error) {
	var j domain.RepairJob
	var status, due, c, u string
	var aid sql.NullString
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT id,project_id,material_id,assignee_id,status,due_at,version,created_at,updated_at FROM repair_jobs WHERE id=?", id).Scan(&j.ID, &j.ProjectID, &j.MaterialID, &aid, &status, &due, &j.Version, &c, &u)
	if err == sql.ErrNoRows {
		return j, domain.ErrNotFound
	}
	if err != nil {
		return j, err
	}
	j.AssigneeID = aid.String
	j.Status = domain.JobStatus(status)
	j.DueAt, _ = time.Parse(time.RFC3339Nano, due)
	j.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
	j.UpdatedAt, _ = time.Parse(time.RFC3339Nano, u)
	return j, nil
}
func (s JobStore) Transition(ctx context.Context, id string, from, to domain.JobStatus, version int64) error {
	r, err := s.DB.SQL.ExecContext(ctx, "UPDATE repair_jobs SET status=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?", to, time.Now().UTC(), id, from, version)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (s JobStore) TransitionTx(ctx context.Context, tx *sql.Tx, id string, from, to domain.JobStatus, version int64) error {
	r, err := tx.ExecContext(ctx, "UPDATE repair_jobs SET status=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?", to, time.Now().UTC(), id, from, version)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s JobStore) Assign(ctx context.Context, id, user string, version int64) error {
	r, err := s.DB.SQL.ExecContext(ctx, "UPDATE repair_jobs SET assignee_id=?,version=version+1,updated_at=? WHERE id=? AND version=?", user, time.Now().UTC(), id, version)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (s JobStore) List(ctx context.Context, status string, limit, offset int) ([]domain.RepairJob, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT id,project_id,material_id,COALESCE(assignee_id,''),status,due_at,version,created_at,updated_at FROM repair_jobs WHERE (?='' OR status=?) ORDER BY created_at DESC LIMIT ? OFFSET ?", status, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.RepairJob{}
	for rows.Next() {
		var j domain.RepairJob
		var d, c, u string
		if err := rows.Scan(&j.ID, &j.ProjectID, &j.MaterialID, &j.AssigneeID, &j.Status, &d, &j.Version, &c, &u); err != nil {
			return nil, err
		}
		j.DueAt, _ = time.Parse(time.RFC3339Nano, d)
		j.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
		j.UpdatedAt, _ = time.Parse(time.RFC3339Nano, u)
		out = append(out, j)
	}
	return out, rows.Err()
}
