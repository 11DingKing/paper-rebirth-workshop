package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s MaterialStore) ReserveAndCreateJob(ctx context.Context, projectID, materialID string) (string, error) {
	result, err := s.DB.SQL.ExecContext(ctx, "UPDATE materials SET available=available-1,reserved=reserved+1,version=version+1 WHERE id=? AND available>0", materialID)
	if err != nil {
		return "", err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return "", domain.ErrCapacity
	}
	var id string
	err = s.DB.SQL.QueryRowContext(ctx, "INSERT INTO repair_jobs(id,project_id,material_id,status,due_at,version,created_at,updated_at) VALUES(lower(hex(randomblob(16))),?,?,?,datetime('now','+1 day'),0,datetime('now'),datetime('now')) RETURNING id", projectID, materialID, domain.JobReceived).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s MaterialStore) ReservationTransaction(ctx context.Context, fn func(*sql.Tx) error) error {
	return s.DB.WithTx(ctx, fn)
}
