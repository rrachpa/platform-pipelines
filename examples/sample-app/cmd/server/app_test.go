package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testApp() *app {
	return newApp("test-sha", slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func get(t *testing.T, h http.Handler, path string) (int, map[string]string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("GET %s: invalid JSON %q: %v", path, rec.Body.String(), err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("GET %s: Content-Type = %q, want application/json", path, ct)
	}
	return rec.Code, body
}

func TestRoutes(t *testing.T) {
	h := testApp().routes()
	tests := []struct {
		path       string
		wantStatus int
		wantKey    string
		wantValue  string
	}{
		{"/", http.StatusOK, "version", "test-sha"},
		{"/healthz", http.StatusOK, "status", "ok"},
		{"/readyz", http.StatusOK, "status", "ready"},
		{"/version", http.StatusOK, "version", "test-sha"},
		{"/does-not-exist", http.StatusNotFound, "error", "not found"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			status, body := get(t, h, tt.path)
			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if body[tt.wantKey] != tt.wantValue {
				t.Errorf("%s = %q, want %q", tt.wantKey, body[tt.wantKey], tt.wantValue)
			}
		})
	}
}

func TestReadinessFailsWhileDraining(t *testing.T) {
	a := testApp()
	h := a.routes()

	a.setReady(false)
	status, body := get(t, h, "/readyz")
	if status != http.StatusServiceUnavailable || body["status"] != "draining" {
		t.Fatalf("draining: got %d %v, want 503 draining", status, body)
	}

	// Liveness must stay green while draining, or Kubernetes would restart
	// the pod mid-shutdown.
	if status, _ := get(t, h, "/healthz"); status != http.StatusOK {
		t.Fatalf("healthz while draining = %d, want 200", status)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	testApp().routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz = %d, want 405", rec.Code)
	}
}

func TestEnvHelpers(t *testing.T) {
	t.Setenv("PORT", "9090")
	if got := envOr("PORT", "8080"); got != "9090" {
		t.Errorf("envOr = %q, want 9090", got)
	}
	if got := envOr("UNSET_VAR_FOR_TEST", "fallback"); got != "fallback" {
		t.Errorf("envOr fallback = %q", got)
	}

	t.Setenv("SHUTDOWN_DELAY", "2s")
	if got := durationOr("SHUTDOWN_DELAY", time.Second); got != 2*time.Second {
		t.Errorf("durationOr = %v, want 2s", got)
	}
	t.Setenv("SHUTDOWN_DELAY", "not-a-duration")
	if got := durationOr("SHUTDOWN_DELAY", time.Second); got != time.Second {
		t.Errorf("durationOr invalid = %v, want fallback 1s", got)
	}
}
