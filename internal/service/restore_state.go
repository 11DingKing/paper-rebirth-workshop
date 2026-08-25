package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Jobs) RestoreFromArchive(ctx context.Context, actor domain.User, jobID string, status domain.JobStatus) error {
	if err := domain.RequireRole(actor.Role, domain.RoleCurator); err != nil { return err }
	if !domain.Active(status) { return domain.ErrInvalidState }
	return s.Jobs.RestoreState(ctx, jobID, status, actor.ID)
}
