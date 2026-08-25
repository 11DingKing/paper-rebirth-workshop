package service

import (
	"context"
	"errors"
	"testing"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func TestMissingAssigneeReturnsNotFoundInsteadOfPanicking(t *testing.T) {
	f := newFixture(t)
	_, err := f.jobs.RequireAssignee(context.Background(), "missing-job")
	if !errors.Is(err, domain.ErrNotFound) { t.Fatalf("expected not found, got %v", err) }
}
