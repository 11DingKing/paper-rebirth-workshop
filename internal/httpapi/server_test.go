package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/service"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"github.com/11DingKing/paper-rebirth-workshop/pkg/clock"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type apiFixture struct {
	server *httptest.Server
	db     *store.DB
}

func newAPI(t *testing.T) apiFixture {
	d, e := store.Open(context.Background(), filepath.Join(t.TempDir(), "api.db"))
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Migrate(context.Background(), d); e != nil {
		t.Fatal(e)
	}
	auth := service.Auth{Users: store.UserStore{DB: d}, Sessions: store.SessionStore{DB: d}, Clock: clock.Fixed{T: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, Secret: "api"}
	api := &Server{Auth: auth, Projects: service.Projects{Store: store.ProjectStore{DB: d}}, Jobs: service.Jobs{DB: d, Jobs: store.JobStore{DB: d}, Projects: store.ProjectStore{DB: d}, Materials: store.MaterialStore{DB: d}, Audits: store.AuditStore{DB: d}, Idempotency: store.IdempotencyStore{DB: d}}, Quality: service.Quality{DB: d, Jobs: store.JobStore{DB: d}, Checks: store.QualityStore{DB: d}, Audits: store.AuditStore{DB: d}}, Delivery: service.Delivery{DB: d, Jobs: store.JobStore{DB: d}, Checks: store.QualityStore{DB: d}, Deliveries: store.DeliveryStore{DB: d}, Audits: store.AuditStore{DB: d}}, Materials: service.Materials{Store: store.MaterialStore{DB: d}}, Started: time.Now()}
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(func() { srv.Close(); d.Close() })
	return apiFixture{srv, d}
}
func request(t *testing.T, client *http.Client, method, url, token string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	return resp
}
func TestHealthAndReady(t *testing.T) {
	f := newAPI(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		resp := request(t, f.server.Client(), http.MethodGet, f.server.URL+path, "", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("%s status=%d", path, resp.StatusCode)
		}
		resp.Body.Close()
		if resp.Header.Get("X-Request-ID") == "" {
			t.Fatal("request id missing")
		}
	}
}
func TestRegisterLoginLogout(t *testing.T) {
	f := newAPI(t)
	resp := request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/register", "", map[string]any{"email": "http@example.com", "password": "password1", "role": domain.RoleArtisan})
	if resp.StatusCode != 201 {
		t.Fatalf("register=%d", resp.StatusCode)
	}
	resp.Body.Close()
	resp = request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/login", "", map[string]any{"email": "http@example.com", "password": "password1"})
	if resp.StatusCode != 200 {
		t.Fatalf("login=%d", resp.StatusCode)
	}
	var login map[string]any
	json.NewDecoder(resp.Body).Decode(&login)
	resp.Body.Close()
	token, ok := login["token"].(string)
	if !ok || token == "" {
		t.Fatal("token missing")
	}
	resp = request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/logout", token, nil)
	if resp.StatusCode != 204 {
		t.Fatalf("logout=%d", resp.StatusCode)
	}
	resp.Body.Close()
}
func TestUnauthorizedAndErrors(t *testing.T) {
	f := newAPI(t)
	resp := request(t, f.server.Client(), http.MethodGet, f.server.URL+"/v1/jobs", "", nil)
	if resp.StatusCode != 401 {
		t.Fatalf("unauth=%d", resp.StatusCode)
	}
	var value map[string]any
	json.NewDecoder(resp.Body).Decode(&value)
	resp.Body.Close()
	if value["request_id"] == nil {
		t.Fatal("request id absent")
	}
	resp = request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/register", "", map[string]any{"email": "bad", "password": "short", "role": "visitor"})
	if resp.StatusCode < 400 {
		t.Fatalf("bad register=%d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "error") {
		t.Fatal("error body missing")
	}
}
func TestProjectAndMaterialEndpoints(t *testing.T) {
	f := newAPI(t)
	request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/register", "", map[string]any{"email": "curator@example.com", "password": "password1", "role": "curator"}).Body.Close()
	resp := request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/auth/login", "", map[string]any{"email": "curator@example.com", "password": "password1"})
	var login map[string]any
	json.NewDecoder(resp.Body).Decode(&login)
	resp.Body.Close()
	token := login["token"].(string)
	resp = request(t, f.server.Client(), http.MethodPost, f.server.URL+"/v1/materials", token, map[string]any{"name": "gold", "available": 3})
	if resp.StatusCode != 201 {
		t.Fatalf("material=%d", resp.StatusCode)
	}
	resp.Body.Close()
	resp = request(t, f.server.Client(), http.MethodGet, f.server.URL+"/v1/materials?limit=10", token, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("list=%d", resp.StatusCode)
	}
	resp.Body.Close()
}
