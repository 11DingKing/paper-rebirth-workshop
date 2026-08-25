package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (r Recovery) ProcessDelivery(ctx context.Context, actor domain.User, attemptID string, deliver func(context.Context) error) error {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil { return err }
	if err := r.Attempts.MarkDone(ctx, attemptID); err != nil { return err }
	if err := deliver(ctx); err != nil { return fmt.Errorf("delivery failed: %w", err) }
	return nil
}
