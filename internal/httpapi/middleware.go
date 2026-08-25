package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/observability"
	"github.com/google/uuid"
	"net/http"
	"strings"
)

type ctxKey struct{}

func requestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(observability.WithRequestID(r.Context(), id)))
	})
}
func (s *Server) authContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" {
			writeError(w, r, domain.ErrUnauthenticated)
			return
		}
		u, session, err := s.Auth.Authenticate(r.Context(), token)
		if err != nil {
			writeError(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, u)
		ctx = context.WithValue(ctx, sessionKey{}, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type sessionKey struct{}

func userFrom(ctx context.Context) (domain.User, bool) {
	u, ok := ctx.Value(ctxKey{}).(domain.User)
	return u, ok
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	msg := "服务暂时不可用"
	switch {
	case errors.Is(err, domain.ErrUnauthenticated), errors.Is(err, domain.ErrExpired):
		status = http.StatusUnauthorized
		code = "unauthorized"
		msg = "登录已失效"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		code = "forbidden"
		msg = "当前角色无权执行该操作"
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		code = "not_found"
		msg = "资源不存在"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidState):
		status = http.StatusConflict
		code = "conflict"
		msg = "当前状态不允许该操作"
	case errors.Is(err, domain.ErrCapacity):
		status = http.StatusUnprocessableEntity
		code = "capacity"
		msg = "可用材料不足"
	}
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}, "request_id": r.Header.Get("X-Request-ID")})
}
