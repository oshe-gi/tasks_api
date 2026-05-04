package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"tasks_api/run"
	"tasks_api/task"
)

func setup() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return New()
}

// createRun POSTs /runs and returns the allocated run id.
func createRun(t *testing.T, r *gin.Engine, payload string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/runs", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("create run: expected 202, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	return resp["run_id"].(string)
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
	if resp["run_id"] == "" {
		t.Fatalf("missing run_id in %v", resp)
	}
	if resp["status"] != "queued" {
		t.Fatalf("expected status queued, got %v", resp["status"])
	}
}

func TestGetRun(t *testing.T) {
	r := setup()
	id := createRun(t, r, `{"scenario":"demo","count":5,"seed":42,"max_concurrency":3}`)

	req := httptest.NewRequest(http.MethodGet, "/runs/"+id, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var rn run.Run
	if err := json.Unmarshal(w.Body.Bytes(), &rn); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if rn.ID != id {
		t.Fatalf("expected id %q, got %q", id, rn.ID)
	}
	if rn.Count != 5 || rn.MaxConcurrency != 3 || rn.Seed != 42 {
		t.Fatalf("unexpected run: %+v", rn)
	}
	if rn.Status != run.StatusQueued {
		t.Fatalf("expected status queued, got %q", rn.Status)
	}
}

func TestGetRunNotFound(t *testing.T) {
	r := setup()
	req := httptest.NewRequest(http.MethodGet, "/runs/nope", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestGetRunTasks(t *testing.T) {
	r := setup()
	id := createRun(t, r, `{"scenario":"demo","count":3,"seed":1,"max_concurrency":2}`)

	req := httptest.NewRequest(http.MethodGet, "/runs/"+id+"/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var tasks []task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	for i, tk := range tasks {
		if tk.Status != task.StatusPending {
			t.Fatalf("task[%d] status=%q, want pending", i, tk.Status)
		}
	}
}
