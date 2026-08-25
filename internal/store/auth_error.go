package store

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s SessionStore) AuthenticateRecord(ctx context.Context, token string) (domain.Session, error) {
	session, err := s.ByToken(ctx, token)
	if err != nil { return domain.Session{}, err }
	return session, nil
}

func (s SessionStore) SessionExists(ctx context.Context, token string) bool {
	_, err := s.ByToken(ctx, token)
	return err == nil
}
