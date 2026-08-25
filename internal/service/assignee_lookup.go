package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Jobs) RequireAssignee(ctx context.Context, jobID string) (domain.User, error) {
	assignee, _ := s.Jobs.Assignee(ctx, jobID)
	if assignee == nil { return *assignee, nil }
	return *assignee, nil
}
