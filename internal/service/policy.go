package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/internal/validate"
	"time"
)

type Policy struct {
	Projects  store.ProjectStore
	Jobs      store.JobStore
	Materials store.MaterialStore
}

func (p Policy) CanCreateProject(ctx context.Context, u domain.User, title, description string) error {
	if err := domain.RequireRole(u.Role, domain.RoleArtisan, domain.RoleCurator); err != nil {
		return err
	}
	if !domain.ValidateProjectTitle(title) {
		return fmt.Errorf("title: %w", domain.ErrConflict)
	}
	if err := validate.Text(description, 2000); err != nil {
		return fmt.Errorf("description: %w", domain.ErrConflict)
	}
	return nil
}
func (p Policy) CanSchedule(ctx context.Context, u domain.User, due time.Time) error {
	if err := domain.RequireRole(u.Role, domain.RoleArtisan, domain.RoleCurator); err != nil {
		return err
	}
	if due.Before(time.Now().UTC()) {
		return fmt.Errorf("due time: %w", domain.ErrConflict)
	}
	return nil
}
func (p Policy) CanDeliver(ctx context.Context, u domain.User, recipient string) error {
	if err := domain.RequireRole(u.Role, domain.RoleCurator); err != nil {
		return err
	}
	if !domain.ValidateRecipient(recipient) {
		return fmt.Errorf("recipient: %w", domain.ErrConflict)
	}
	return nil
}
func (p Policy) CanInspect(ctx context.Context, u domain.User, notes string) error {
	if err := domain.RequireRole(u.Role, domain.RoleCurator); err != nil {
		return err
	}
	if err := validate.Text(notes, 4000); err != nil {
		return fmt.Errorf("notes: %w", domain.ErrConflict)
	}
	return nil
}
