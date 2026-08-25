package worker

import (
	"context"
	"testing"
	"time"
)

func TestBackoffGrowthAndCap(t *testing.T) {
	b := Backoff{Base: time.Millisecond, Max: 4 * time.Millisecond}
	if b.Delay(1) != time.Millisecond {
		t.Fatalf("first=%v", b.Delay(1))
	}
	if b.Delay(2) != 2*time.Millisecond {
		t.Fatalf("second=%v", b.Delay(2))
	}
	if b.Delay(5) != 4*time.Millisecond {
		t.Fatalf("capped=%v", b.Delay(5))
	}
}
func TestWaitHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Wait(ctx, time.Hour); err != context.Canceled {
		t.Fatalf("wait=%v", err)
	}
}
func TestRetryableLimit(t *testing.T) {
	if !Retryable(1, 3) {
		t.Fatal("first retry rejected")
	}
	if !Retryable(2, 3) {
		t.Fatal("second retry rejected")
	}
	if Retryable(3, 3) {
		t.Fatal("limit retry accepted")
	}
}
