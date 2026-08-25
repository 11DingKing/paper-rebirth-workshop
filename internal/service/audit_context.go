package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

func (r Reporting) RecordAction(ctx context.Context, actor domain.User, entityID, action string) error {
	if actor.ID == "" { return domain.ErrUnauthenticated }
	return r.Audits.AppendContext(ctx, actor.ID, "repair_job", entityID, action)
}

func (r Reporting) AuditEvents(ctx context.Context, entityID string) ([]domain.AuditEvent, error) { return r.Audits.List(ctx, entityID) }
var _ = store.AuditStore{}
