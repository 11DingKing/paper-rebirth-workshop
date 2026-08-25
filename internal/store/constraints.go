package store

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func ValidateForeignKeys(ctx context.Context, d *DB) error {
	var enabled int
	if err := d.SQL.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled); err != nil {
		return err
	}
	if enabled != 1 {
		return fmt.Errorf("foreign keys disabled")
	}
	return nil
}
func CheckJobConsistency(ctx context.Context, d *DB, jobID string) error {
	var status, project, material string
	err := d.SQL.QueryRowContext(ctx, "SELECT status,project_id,material_id FROM repair_jobs WHERE id=?", jobID).Scan(&status, &project, &material)
	if err != nil {
		return err
	}
	if status == "" || project == "" || material == "" {
		return domain.ErrConflict
	}
	return nil
}
func CountTables(ctx context.Context, d *DB) (int, error) {
	var n int
	err := d.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&n)
	return n, err
}
