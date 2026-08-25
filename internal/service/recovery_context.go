package service

import (
	"context"
	"time"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

func (r Recovery) EnqueueWithContext(ctx context.Context, actor domain.User, jobID string, when time.Time) error {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil { return err }
	return r.Attempts.ScheduleContext(ctx, jobID, when)
}

func (r Recovery) ScheduledFor(ctx context.Context, jobID string) (int, error) { return r.Attempts.ScheduledCount(ctx, jobID) }

var _ = store.AttemptStore{}
