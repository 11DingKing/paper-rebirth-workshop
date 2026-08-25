package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Materials) ReserveWithCallback(ctx context.Context, actor domain.User, materialID string, callback func() error) error {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil { return err }
	return s.Store.UpdateWithCallback(ctx, materialID, func(_ *sql.Tx) error {
		return callback()
	})
}
