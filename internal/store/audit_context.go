package store

import (
	"context"
	"github.com/google/uuid"
	"time"
)

type requestContextKey struct{}
func WithRequestID(ctx context.Context, id string) context.Context { return context.WithValue(ctx, requestContextKey{}, id) }
func RequestID(ctx context.Context) string { value, _ := ctx.Value(requestContextKey{}).(string); return value }

func (s AuditStore) AppendContext(ctx context.Context, actor, entityType, entityID, action string) error {
	_, err := s.DB.SQL.ExecContext(context.Background(), "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,result,request_id,created_at) VALUES(?,?,?,?,?,?,?,?)", uuid.NewString(), actor, entityType, entityID, action, "ok", RequestID(context.Background()), time.Now().UTC())
	return err
}
