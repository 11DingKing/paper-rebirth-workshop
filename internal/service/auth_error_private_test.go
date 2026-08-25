package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
)

func TestExpiredSessionPreservesSentinelForHTTPMapping(t *testing.T) {
	f := newFixture(t)
	session, err := f.auth.Login(context.Background(), "artisan@example.com", "password1")
	if err != nil { t.Fatal(err) }
	f.auth.Clock = clock.Fixed{T: session.ExpiresAt.Add(time.Second)}
	_, err = f.auth.AuthenticateForHTTP(context.Background(), session.TokenHash)
	if !errors.Is(err, domain.ErrExpired) { t.Fatalf("expired sentinel lost: %v", err) }
}
