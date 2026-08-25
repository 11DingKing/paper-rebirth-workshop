package store

import (
	"context"
	"database/sql"
)

func Migrate(ctx context.Context, d *DB) error {
	_, err := d.SQL.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`)
	if err != nil {
		return err
	}
	var version int
	_ = d.SQL.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&version)
	if version < 1 {
		if err = applyV1(ctx, d); err != nil {
			return err
		}
	}
	return nil
}
func applyV1(ctx context.Context, d *DB) error {
	stmts := []string{
		`CREATE TABLE users(id TEXT PRIMARY KEY,email TEXT NOT NULL UNIQUE,password_hash TEXT NOT NULL,role TEXT NOT NULL,active INTEGER NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE sessions(id TEXT PRIMARY KEY,user_id TEXT NOT NULL REFERENCES users(id),token_hash TEXT NOT NULL UNIQUE,expires_at TEXT NOT NULL,revoked_at TEXT,created_at TEXT NOT NULL)`,
		`CREATE TABLE projects(id TEXT PRIMARY KEY,title TEXT NOT NULL,description TEXT NOT NULL,owner_id TEXT NOT NULL REFERENCES users(id),status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)`,
		`CREATE TABLE materials(id TEXT PRIMARY KEY,name TEXT NOT NULL,available INTEGER NOT NULL,reserved INTEGER NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE repair_jobs(id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),material_id TEXT NOT NULL REFERENCES materials(id),assignee_id TEXT REFERENCES users(id),status TEXT NOT NULL,due_at TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,UNIQUE(project_id))`,
		`CREATE TABLE quality_checks(id TEXT PRIMARY KEY,job_id TEXT NOT NULL REFERENCES repair_jobs(id),inspector_id TEXT NOT NULL REFERENCES users(id),passed INTEGER NOT NULL,notes TEXT NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE deliveries(id TEXT PRIMARY KEY,job_id TEXT NOT NULL UNIQUE REFERENCES repair_jobs(id),recipient TEXT NOT NULL,delivered_at TEXT NOT NULL,confirmed_by TEXT NOT NULL)`,
		`CREATE TABLE audit_events(id TEXT PRIMARY KEY,actor_id TEXT REFERENCES users(id),entity_type TEXT NOT NULL,entity_id TEXT NOT NULL,action TEXT NOT NULL,result TEXT NOT NULL,request_id TEXT NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE idempotency_keys(key TEXT PRIMARY KEY,user_id TEXT NOT NULL REFERENCES users(id),request_hash TEXT NOT NULL,response TEXT NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE job_attempts(id TEXT PRIMARY KEY,job_id TEXT NOT NULL REFERENCES repair_jobs(id),attempt INTEGER NOT NULL,next_attempt_at TEXT NOT NULL,status TEXT NOT NULL,last_error TEXT NOT NULL)`,
		`CREATE INDEX idx_jobs_status_due ON repair_jobs(status,due_at)`, `CREATE INDEX idx_audit_entity ON audit_events(entity_type,entity_id,created_at)`,
	}
	return d.WithTx(ctx, func(tx *sql.Tx) error {
		for _, stmt := range stmts {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES(1,datetime('now'))")
		return err
	})
}
