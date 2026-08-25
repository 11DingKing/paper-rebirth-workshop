package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Materials) ReserveForRepair(ctx context.Context, actor domain.User, projectID, materialID string) (string, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil {
		return "", err
	}
	if projectID == "" || materialID == "" {
		return "", domain.ErrNotFound
	}
	return s.Store.ReserveAndCreateJob(ctx, projectID, materialID)
}
