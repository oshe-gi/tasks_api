package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func setup() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return New()
}

func TestPing(t *testing.T) {
	r := setup()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if got := w.Body.String(); got != "PONG" {
		t.Fatalf("expected body %q, got %q", "PONG", got)
	}
}

func TestPostRuns(t *testing.T) {
	r := setup()
	body := strings.NewReader(`{"scenario":"demo","count":5,"seed":42,"max_concurrency":3}`)
	req := httptest.NewRequest(http.MethodPost, "/runs", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status 202, got %d", w.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, ok := resp["run_id"]; !ok {
		t.Fatalf("missing run_id in %v", resp)
	}
	if resp["status"] != "queued" {
		t.Fatalf("expected status queued, got %v", resp["status"])
	}
}

func TestGetRun(t *testing.T) {
	r := setup()
	req := httptest.NewRequest(http.MethodGet, "/runs/abc", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var run Run
	if err := json.Unmarshal(w.Body.Bytes(), &run); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if run.ID != "abc" {
		t.Fatalf("expected id abc, got %q", run.ID)
	}
}

func TestGetRunTasks(t *testing.T) {
	r := setup()
	req := httptest.NewRequest(http.MethodGet, "/runs/abc/tasks", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var tasks []Task
	if err := json.Unmarshal(w.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
}
