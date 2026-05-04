package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"tasks_api/run"
	"tasks_api/scheduler"
	"tasks_api/store"
	"tasks_api/task"
)

func setup() (*gin.Engine, *store.Store) {
	gin.SetMode(gin.TestMode)
	s := store.New()
	sched := scheduler.New(s)
	// Force every attempt to time out so runs finish quickly with failed tasks.
	sched.WithAttemptTimeout(10 * time.Millisecond)
	return New(s, sched), s
}

func waitForRunTerminal(t *testing.T, s *store.Store, id string) *run.Run {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		r := s.GetRun(id)
		if r != nil && (r.Status == run.StatusCompleted || r.Status == run.StatusFailed) {
			return r
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("run %s did not reach terminal state", id)
	return nil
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
	r, _ := setup()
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
	r, _ := setup()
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
	r, s := setup()
	id := createRun(t, r, `{"scenario":"demo","count":5,"seed":42,"max_concurrency":3}`)
	waitForRunTerminal(t, s, id)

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
	if rn.Status != run.StatusCompleted && rn.Status != run.StatusFailed {
		t.Fatalf("expected terminal status, got %q", rn.Status)
	}
}

func TestGetRunNotFound(t *testing.T) {
	r, _ := setup()
	req := httptest.NewRequest(http.MethodGet, "/runs/nope", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestGetRunTasks(t *testing.T) {
	r, s := setup()
	id := createRun(t, r, `{"scenario":"demo","count":3,"seed":1,"max_concurrency":2}`)
	waitForRunTerminal(t, s, id)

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
		if tk.Status != task.StatusCompleted && tk.Status != task.StatusFailed {
			t.Fatalf("task[%d] status=%q, want terminal", i, tk.Status)
		}
	}
}
