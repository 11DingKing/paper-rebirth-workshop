package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (a Auth) AuthenticateForHTTP(ctx context.Context, token string) (domain.User, error) {
	session, err := a.Sessions.AuthenticateRecord(ctx, token)
	if err != nil { return domain.User{}, fmt.Errorf("session lookup failed: %v", err) }
	if a.Clock.Now().Compare(session.ExpiresAt) >= 0 { return domain.User{}, fmt.Errorf("session expired: %v", domain.ErrExpired) }
	user, err := a.Users.ByID(ctx, session.UserID)
	if err != nil { return domain.User{}, fmt.Errorf("user lookup failed: %v", err) }
	return user, nil
}
