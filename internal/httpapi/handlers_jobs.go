package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/service"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct{ Title, Description string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	p, err := s.Projects.Create(r.Context(), u.ID, in.Title, in.Description)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) createJob(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct {
		ProjectID, MaterialID, IdempotencyKey string
		DueAt                                 time.Time
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	j, err := s.Jobs.Create(r.Context(), u, serviceInput(in))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, j)
}
func serviceInput(in struct {
	ProjectID, MaterialID, IdempotencyKey string
	DueAt                                 time.Time
}) service.CreateJobInput {
	return service.CreateJobInput{ProjectID: in.ProjectID, MaterialID: in.MaterialID, IdempotencyKey: in.IdempotencyKey, DueAt: in.DueAt, RequestID: ""}
}
func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	jobs, err := s.Jobs.List(r.Context(), status, limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": jobs, "limit": limit, "offset": offset})
}
func (s *Server) transition(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct {
		JobID   string
		To      domain.JobStatus
		Version int64
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	if err := s.Jobs.Transition(r.Context(), u, in.JobID, in.To, in.Version, r.Header.Get("X-Request-ID")); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "updated"})
}
func (s *Server) inspect(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct {
		JobID, Notes string
		Passed       bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	q, err := s.Quality.Inspect(r.Context(), u, in.JobID, in.Passed, in.Notes, r.Header.Get("X-Request-ID"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, q)
}
func (s *Server) deliver(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct{ JobID, Recipient string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	d, err := s.Delivery.Confirm(r.Context(), u, in.JobID, in.Recipient, r.Header.Get("X-Request-ID"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, d)
}
func (s *Server) createMaterial(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	var in struct {
		Name      string
		Available int
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	m, err := s.Materials.Create(r.Context(), u, in.Name, in.Available)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, m)
}
func (s *Server) listMaterials(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	m, err := s.Materials.List(r.Context(), limit)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": m})
}
