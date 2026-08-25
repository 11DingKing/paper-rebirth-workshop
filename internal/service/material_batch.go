package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Materials) ReserveQuantityForRepair(ctx context.Context, actor domain.User, materialID string, quantity int) error {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil { return err }
	if quantity <= 0 { return domain.ErrConflict }
	return s.Store.ReserveQuantity(ctx, materialID, quantity)
}
