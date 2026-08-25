package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

type Projects struct{ Store store.ProjectStore }

func (s Projects) Create(ctx context.Context, owner, title, description string) (domain.Project, error) {
	if title == "" || description == "" {
		return domain.Project{}, domain.ErrConflict
	}
	return s.Store.Create(ctx, owner, title, description)
}
func (s Projects) Get(ctx context.Context, id string) (domain.Project, error) {
	return s.Store.ByID(ctx, id)
}
