package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"time"
)

type Recovery struct {
	Attempts store.AttemptStore
	Audits   store.AuditStore
}

func (r Recovery) Enqueue(ctx context.Context, actor domain.User, jobID string, when time.Time) error {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil {
		return err
	}
	if err := r.Attempts.Schedule(ctx, jobID, when); err != nil {
		return fmt.Errorf("schedule: %w", err)
	}
	return nil
}
func (r Recovery) Retry(ctx context.Context, id string, number int, last error, permanent bool) error {
	if number < 1 {
		return domain.ErrConflict
	}
	if err := r.Attempts.Finish(ctx, id, number, last.Error(), permanent); err != nil {
		return fmt.Errorf("finish attempt: %w", err)
	}
	return nil
}
func (r Recovery) Pending(ctx context.Context) (int, error) { return r.Attempts.PendingCount(ctx) }
