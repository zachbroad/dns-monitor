package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachbroad/dns-monitor/internal/store"
)

func newTestServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	srv, err := New(s)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, s
}

func seed(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	rows := []store.Check{
		{Target: "a", Host: "a.com", Type: "A", Result: "1.1.1.1", LatencyMS: 10, CheckedAt: now},
		{Target: "a", Host: "a.com", Type: "A", Result: "1.1.1.1", LatencyMS: 20, CheckedAt: now.Add(time.Second)},
		{Target: "b", Host: "b.com", Type: "A", Error: "nope", LatencyMS: 5, CheckedAt: now.Add(2 * time.Second)},
	}
	for _, r := range rows {
		if err := s.Insert(ctx, r); err != nil {
			t.Fatalf("Insert: %v", err)
		}
	}
}

func doReq(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestHealthz(t *testing.T) {
	srv, _ := newTestServer(t)
	rr := doReq(t, srv.Handler(), "GET", "/healthz")
	if rr.Code != 200 {
		t.Errorf("code = %d", rr.Code)
	}
	if rr.Body.String() != "ok" {
		t.Errorf("body = %q", rr.Body.String())
	}
}

func TestIndex(t *testing.T) {
	srv, _ := newTestServer(t)
	rr := doReq(t, srv.Handler(), "GET", "/")
	if rr.Code != 200 {
		t.Errorf("code = %d", rr.Code)
	}
	if rr.Body.Len() == 0 {
		t.Error("empty body")
	}
}

func TestTargetPage(t *testing.T) {
	srv, _ := newTestServer(t)
	rr := doReq(t, srv.Handler(), "GET", "/targets/a")
	if rr.Code != 200 {
		t.Errorf("code = %d", rr.Code)
	}
}

func TestPartialStatus(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/partials/status")
	if rr.Code != 200 {
		t.Fatalf("code = %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "a") || !strings.Contains(body, "b") {
		t.Errorf("missing targets in body: %s", body)
	}
}

func TestPartialRecent(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/partials/recent")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
}

func TestPartialTarget(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/partials/target/a")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
}

func TestAPIChecks(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/api/checks")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var checks []store.Check
	if err := json.Unmarshal(rr.Body.Bytes(), &checks); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(checks) != 3 {
		t.Errorf("len = %d, want 3", len(checks))
	}
}

func TestAPIStatus(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/api/status")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
	var checks []store.Check
	if err := json.Unmarshal(rr.Body.Bytes(), &checks); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(checks) != 2 {
		t.Errorf("len = %d, want 2", len(checks))
	}
}

func TestAPITarget(t *testing.T) {
	srv, s := newTestServer(t)
	seed(t, s)
	rr := doReq(t, srv.Handler(), "GET", "/api/targets/a")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
	var payload struct {
		Stats   store.TargetStats `json:"stats"`
		History []store.Check     `json:"history"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if payload.Stats.Target != "a" {
		t.Errorf("Stats.Target = %q", payload.Stats.Target)
	}
	if payload.Stats.Total != 2 {
		t.Errorf("Stats.Total = %d", payload.Stats.Total)
	}
	if len(payload.History) != 2 {
		t.Errorf("history len = %d", len(payload.History))
	}
}

func TestAPITargetUnknown(t *testing.T) {
	srv, _ := newTestServer(t)
	rr := doReq(t, srv.Handler(), "GET", "/api/targets/unknown")
	if rr.Code != 200 {
		t.Fatalf("code = %d", rr.Code)
	}
}

func TestFormatFloat(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{0, "0.0"},
		{1.2345, "1.2"},
		{99.95, "100.0"},
	}
	for _, tc := range tests {
		if got := formatFloat(tc.in); got != tc.want {
			t.Errorf("formatFloat(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
