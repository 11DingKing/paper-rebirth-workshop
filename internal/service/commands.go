package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/validate"
	"strings"
	"time"
)

type CommandValidator struct{}

func (CommandValidator) Project(title, description string) error {
	if !domain.ValidateProjectTitle(title) {
		return fmt.Errorf("title required")
	}
	if err := validate.Text(strings.TrimSpace(description), 2000); err != nil {
		return err
	}
	return nil
}
func (CommandValidator) Job(project, material string, due time.Time) error {
	if project == "" || material == "" {
		return domain.ErrNotFound
	}
	if due.Before(time.Now().UTC()) {
		return domain.ErrConflict
	}
	return nil
}
func (CommandValidator) Transition(from, to domain.JobStatus) error {
	if !domain.CanTransition(from, to) {
		return domain.ErrInvalidState
	}
	return nil
}
func (CommandValidator) Pagination(limit, offset int) (int, int) { return validate.Page(limit, offset) }
func (CommandValidator) Context(ctx context.Context) error {
	if ctx == nil {
		return domain.ErrConflict
	}
	return ctx.Err()
}
func (CommandValidator) Role(role domain.Role) error {
	if !domain.ValidateRole(role) {
		return domain.ErrForbidden
	}
	return nil
}
func (CommandValidator) Recipient(value string) error {
	if !domain.ValidateRecipient(value) {
		return domain.ErrConflict
	}
	return nil
}
