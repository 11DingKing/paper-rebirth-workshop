package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

type Materials struct{ Store store.MaterialStore }

func (s Materials) Create(ctx context.Context, actor domain.User, name string, available int) (domain.Material, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleCurator); err != nil {
		return domain.Material{}, err
	}
	if available < 1 {
		return domain.Material{}, domain.ErrCapacity
	}
	return s.Store.Create(ctx, name, available)
}
func (s Materials) List(ctx context.Context, limit int) ([]domain.Material, error) {
	return s.Store.List(ctx, limit)
}
