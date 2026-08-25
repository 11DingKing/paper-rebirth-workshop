package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"net/http"
)

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email, Password string
		Role            domain.Role
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	u, err := s.Auth.Register(r.Context(), in.Email, in.Password, in.Role)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": u.ID, "email": u.Email, "role": u.Role})
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, r, domain.ErrConflict)
		return
	}
	session, err := s.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": session.TokenHash, "expires_at": session.ExpiresAt})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if len(token) > 7 {
		token = token[7:]
	}
	if err := s.Auth.Logout(r.Context(), token); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}
