package worker

import (
	"context"
	"math"
	"time"
)

type Backoff struct{ Base, Max time.Duration }

func (b Backoff) Delay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if b.Base <= 0 {
		b.Base = time.Second
	}
	if b.Max <= 0 {
		b.Max = 5 * time.Minute
	}
	factor := math.Pow(2, float64(attempt-1))
	delay := time.Duration(float64(b.Base) * factor)
	if delay > b.Max {
		return b.Max
	}
	return delay
}
func Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func Retryable(attempt, max int) bool { return attempt < max }
