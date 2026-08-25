package main

import (
	"context"
	"errors"
	"github.com/11DingKing/paper-rebirth-workshop/internal/config"
	"github.com/11DingKing/paper-rebirth-workshop/internal/httpapi"
	"github.com/11DingKing/paper-rebirth-workshop/internal/observability"
	"github.com/11DingKing/paper-rebirth-workshop/internal/service"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/internal/worker"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	db, err := store.Open(ctx, cfg.DatabasePath)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err = store.Migrate(ctx, db); err != nil {
		panic(err)
	}
	log := observability.Logger()
	auth := service.Auth{Users: store.UserStore{DB: db}, Sessions: store.SessionStore{DB: db}, Clock: clock.Real{}, Secret: cfg.SessionSecret}
	projects := service.Projects{Store: store.ProjectStore{DB: db}}
	materials := service.Materials{Store: store.MaterialStore{DB: db}}
	jobs := service.Jobs{DB: db, Jobs: store.JobStore{DB: db}, Projects: store.ProjectStore{DB: db}, Materials: store.MaterialStore{DB: db}, Audits: store.AuditStore{DB: db}, Idempotency: store.IdempotencyStore{DB: db}}
	quality := service.Quality{DB: db, Jobs: store.JobStore{DB: db}, Checks: store.QualityStore{DB: db}, Audits: store.AuditStore{DB: db}}
	delivery := service.Delivery{DB: db, Jobs: store.JobStore{DB: db}, Checks: store.QualityStore{DB: db}, Deliveries: store.DeliveryStore{DB: db}, Audits: store.AuditStore{DB: db}}
	api := &httpapi.Server{Auth: auth, Projects: projects, Jobs: jobs, Quality: quality, Delivery: delivery, Materials: materials, Started: time.Now()}
	w := worker.New(db, time.Duration(cfg.WorkerIntervalSeconds)*time.Second, log)
	w.Start(ctx)
	defer w.Stop()
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Error("server_failed", "error", e)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	log.Info("server_stopped", slog.String("addr", cfg.Addr))
}
