package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
	"github.com/google/uuid"
	"strings"
	"time"
)

type Auth struct {
	Users    store.UserStore
	Sessions store.SessionStore
	Clock    clock.Clock
	Secret   string
}

func (a Auth) Register(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
	if !domain.ValidateRole(role) || !strings.Contains(email, "@") {
		return domain.User{}, domain.ErrForbidden
	}
	if len(password) < 8 {
		return domain.User{}, fmt.Errorf("password: %w", domain.ErrConflict)
	}
	hash := a.hash(password)
	return a.Users.Create(ctx, email, hash, role)
}
func (a Auth) Login(ctx context.Context, email, password string) (domain.Session, error) {
	u, err := a.Users.ByEmail(ctx, email)
	if err != nil {
		return domain.Session{}, err
	}
	if !u.Active || a.hash(password) != u.PasswordHash {
		return domain.Session{}, domain.ErrUnauthenticated
	}
	raw := uuid.NewString() + a.Secret
	token := a.hash(raw)
	return a.Sessions.Create(ctx, u.ID, token, a.Clock.Now().Add(8*time.Hour))
}
func (a Auth) Logout(ctx context.Context, token string) error {
	s, err := a.Sessions.ByToken(ctx, token)
	if err != nil {
		return err
	}
	return a.Sessions.Revoke(ctx, s.ID)
}
func (a Auth) Authenticate(ctx context.Context, token string) (domain.User, domain.Session, error) {
	s, err := a.Sessions.ByToken(ctx, token)
	if err != nil {
		return domain.User{}, s, err
	}
	if s.RevokedAt != nil {
		return domain.User{}, s, domain.ErrUnauthenticated
	}
	if !a.Clock.Now().Before(s.ExpiresAt) {
		return domain.User{}, s, domain.ErrExpired
	}
	u, err := a.Users.ByID(ctx, s.UserID)
	return u, s, err
}
func (a Auth) hash(value string) string {
	sum := sha256.Sum256([]byte(a.Secret + ":" + value))
	return hex.EncodeToString(sum[:])
}

var _ = errors.Is
