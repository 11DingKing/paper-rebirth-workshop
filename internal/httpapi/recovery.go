package httpapi

import (
	"github.com/11DingKing/paper-rebirth-workshop/internal/observability"
	"net/http"
	"runtime/debug"
)

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				observability.Logger().Error("panic_recovered", "value", v, "stack", string(debug.Stack()))
				writeError(w, r, errInternal{})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type errInternal struct{}

func (errInternal) Error() string { return "internal" }
