package httpapi

import (
	"github.com/11DingKing/paper-rebirth-workshop/internal/middleware"
	"github.com/11DingKing/paper-rebirth-workshop/internal/observability"
	"github.com/11DingKing/paper-rebirth-workshop/internal/service"
	"net/http"
	"time"
)

type Server struct {
	Auth      service.Auth
	Projects  service.Projects
	Jobs      service.Jobs
	Quality   service.Quality
	Delivery  service.Delivery
	Materials service.Materials
	Started   time.Time
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("POST /v1/auth/register", s.register)
	mux.HandleFunc("POST /v1/auth/login", s.login)
	mux.Handle("POST /v1/auth/logout", s.authContext(http.HandlerFunc(s.logout)))
	mux.Handle("POST /v1/projects", s.authContext(http.HandlerFunc(s.createProject)))
	mux.Handle("POST /v1/jobs", s.authContext(http.HandlerFunc(s.createJob)))
	mux.Handle("GET /v1/jobs", s.authContext(http.HandlerFunc(s.listJobs)))
	mux.Handle("POST /v1/jobs/transition", s.authContext(http.HandlerFunc(s.transition)))
	mux.Handle("POST /v1/quality", s.authContext(http.HandlerFunc(s.inspect)))
	mux.Handle("POST /v1/deliveries", s.authContext(http.HandlerFunc(s.deliver)))
	mux.Handle("POST /v1/materials", s.authContext(http.HandlerFunc(s.createMaterial)))
	mux.Handle("GET /v1/materials", s.authContext(http.HandlerFunc(s.listMaterials)))
	h := requestContext(mux)
	h = middleware.Security(h)
	h = middleware.Trace(observability.Logger(), h)
	return recoverPanics(h)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "uptime": time.Since(s.Started).String()})
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
