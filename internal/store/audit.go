package store

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/google/uuid"
	"time"
)

type AuditStore struct{ DB *DB }

func (s AuditStore) AppendTx(ctx context.Context, tx *sql.Tx, actor, typ, eid, action, result, request string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,result,request_id,created_at) VALUES(?,?,?,?,?,?,?,?)", uuid.NewString(), actor, typ, eid, action, result, request, time.Now().UTC())
	return err
}
func (s AuditStore) List(ctx context.Context, entityID string) ([]domain.AuditEvent, error) {
	rows, err := s.DB.SQL.QueryContext(ctx, "SELECT id,COALESCE(actor_id,''),entity_type,entity_id,action,result,request_id,created_at FROM audit_events WHERE entity_id=? ORDER BY created_at", entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditEvent{}
	for rows.Next() {
		var a domain.AuditEvent
		var c string
		if err := rows.Scan(&a.ID, &a.ActorID, &a.EntityType, &a.EntityID, &a.Action, &a.Result, &a.RequestID, &c); err != nil {
			return nil, err
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
		out = append(out, a)
	}
	return out, rows.Err()
}
