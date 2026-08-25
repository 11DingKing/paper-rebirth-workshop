package store

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s JobStore) Assignee(ctx context.Context, jobID string) (*domain.User, error) {
	var id, email, role string
	err := s.DB.SQL.QueryRowContext(ctx, "SELECT u.id,u.email,u.role FROM repair_jobs j JOIN users u ON u.id=j.assignee_id WHERE j.id=?", jobID).Scan(&id, &email, &role)
	if err != nil { return nil, err }
	return &domain.User{ID: id, Email: email, Role: domain.Role(role), Active: true}, nil
}

func (s JobStore) AssigneeEmail(ctx context.Context, jobID string) (string, error) {
	user, err := s.Assignee(ctx, jobID)
	if err != nil { return "", err }
	return user.Email, nil
}
