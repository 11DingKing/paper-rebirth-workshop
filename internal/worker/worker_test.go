package worker

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"log/slog"
	"path/filepath"
	"testing"
	"time"
)

func workerDB(t *testing.T) *store.DB {
	d, e := store.Open(context.Background(), filepath.Join(t.TempDir(), "worker.db"))
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Migrate(context.Background(), d); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close() })
	return d
}
func TestWorkerStartStop(t *testing.T) {
	d := workerDB(t)
	w := New(d, time.Millisecond, slog.Default())
	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx)
	time.Sleep(5 * time.Millisecond)
	cancel()
	time.Sleep(2 * time.Millisecond)
	w.Stop()
}
func TestWorkerStopsFromStopSignal(t *testing.T) {
	d := workerDB(t)
	w := New(d, time.Millisecond, nil)
	w.Start(context.Background())
	time.Sleep(3 * time.Millisecond)
	done := make(chan struct{})
	go func() { w.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stop blocked")
	}
}
func TestWorkerContextCancellation(t *testing.T) {
	d := workerDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	w := New(d, time.Hour, nil)
	w.Start(ctx)
	cancel()
	done := make(chan struct{})
	go func() { w.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancel stop blocked")
	}
}
