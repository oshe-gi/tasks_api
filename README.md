# tasks_api

Small Go HTTP service built with Gin that creates background **runs**, splits them into **tasks**, and executes the tasks concurrently with retries and deterministic (seed-based) behavior.

## Structure

- `main.go` — entrypoint; wires dependencies and starts the server
- `server/` — HTTP layer (routes, handlers)

## Run locally

```sh
go run .
```

Server listens on `:8080`.

```sh
curl http://localhost:8080/ping
# PONG
```

## Test

```sh
go test ./...
```

Some tests in `task/` and `scheduler/` exercise the real 2–10 second simulated workload and take ~30–60s total. They are gated by `-short` — skip them for a fast inner loop:

```sh
go test ./... -short
```

Use the full run before committing to cover the success and fail-then-retry-then-fail paths end-to-end.

## Docker

```sh
docker build -t tasks_api .
docker run --rm -p 8080:8080 tasks_api
```

---

## Task

Build a small backend service that:

- creates a `run`;
- splits it into `N` tasks;
- executes tasks in the background;
- runs them in parallel with a `max_concurrency` limit;
- performs **retry** on failure or timeout;
- stores state (implementation choice);
- exposes statuses and results through an API.

## API

### `POST /runs`

Request:

```json
{
  "scenario": "some_scenario_name",
  "count": 5,
  "seed": 42,
  "max_concurrency": 3
}
```

Behavior:

- responds immediately;
- the run continues executing asynchronously in the background.

Response:

```json
{
  "run_id": "123",
  "status": "queued"
}
```

### `GET /runs/{id}`

Returns the current state of the run.

### `GET /runs/{id}/tasks`

Returns the list of tasks for the run.

## Task behavior

Each task is a simulated workload:

- takes **2–10 seconds**;
- may fail;
- may time out;
- returns a result on success.

## Retry / timeout

- if a task fails — **1 retry**;
- if a task times out — **1 retry**;
- after the second failed attempt the task is marked `failed`.

## Seed

Task behavior must be **deterministic** based on `seed`:

- take the run's `seed`;
- derive a child seed for each task;
- guarantee reproducible behavior for identical requests.

## States

### Run

- `queued`
- `running`
- `completed`
- `failed`

### Task

- `pending`
- `running`
- `retrying`
- `completed`
- `failed`

---

## Implementation

The service is organized into four small packages — `task`, `run`, `store`, `server` — plus `scheduler` for background execution. Each package has a single responsibility and depends only on packages below it.

---

## Task module

The `task` package (`task/task.go`) models a single unit of work.

### Types

```go
type Status string

const (
    StatusPending   Status = "pending"
    StatusRunning   Status = "running"
    StatusRetrying  Status = "retrying"
    StatusCompleted Status = "completed"
    StatusFailed    Status = "failed"
)

type Task struct {
    ID     string
    Seed   int64
    Status Status
    Result string
    Error  string
}
```

### Constructor

`task.New(id, seed)` returns a `*Task` with `Status = pending`. The caller owns `ID` assignment and seed derivation (the run supplies a child seed per task so behavior is reproducible).

### Execution — `Perform(ctx) (string, error)`

`Perform` executes one attempt of the simulated workload. It is fully deterministic for a given `Seed`:

1. A `*rand.Rand` is created from `Seed` (`rand.New(rand.NewSource(t.Seed))`).
2. **Duration** — the task sleeps for `2 + rng.Intn(9)` seconds, i.e. a value in `[2s, 10s]`.
3. **Failure flag** — `rng.Float64() < 0.2` decides up-front whether this attempt fails (~20%).
4. While sleeping, `Perform` waits on either the timer or `ctx.Done()`; if the context is cancelled or times out, `ctx.Err()` is returned and the caller (the run scheduler) is responsible for treating it as a timeout and retrying.
5. If the failure flag is set, `Perform` returns an error.
6. Otherwise, `Perform` returns a deterministic result string `ok-<rng.Int()>`.

Because every decision (duration, failure, result payload) is drawn from the seeded RNG in a fixed order, calling `Perform` with the same seed on the same machine yields the same outcome — this is what gives the run-level API its reproducibility guarantee.

### What `Perform` does *not* do

- It does **not** mutate `t.Status`, `t.Result`, or `t.Error`. That is the scheduler's job so it can coordinate `running` / `retrying` / `completed` / `failed` transitions across retries.
- It does **not** implement the retry policy. The scheduler calls `Perform` up to twice (1 retry on failure or timeout) and enforces the per-attempt timeout via `context.WithTimeout`.

---

## Run module

The `run` package (`run/run.go`) models the aggregate: scenario parameters, status, and the ordered list of task IDs that belong to the run.

```go
type Status string
const (
    StatusQueued    Status = "queued"
    StatusRunning   Status = "running"
    StatusCompleted Status = "completed"
    StatusFailed    Status = "failed"
)

type Run struct {
    ID             string
    Scenario       string
    Seed           int64
    Count          int
    MaxConcurrency int
    Status         Status
    TaskIDs        []string
}
```

`run.New(id, scenario, seed, count, maxConcurrency)` returns a `*Run` with `Status = queued` and an empty `TaskIDs` slice (the caller fills it when creating the tasks).

`Run` does not own task objects directly — it holds references (`TaskIDs`) to keep the aggregate serialization-friendly and leave cross-aggregate lookups to the store.

---

## Store module

The `store` package (`store/store.go`) is the single source of truth for persisted state. The in-memory implementation uses two maps guarded by a `sync.RWMutex` and can be replaced later by a DB without touching `server/` or the domain modules.

### Types

```go
type Store struct {
    mu      sync.RWMutex
    runs    map[string]*run.Run
    tasks   map[string]*task.Task
    lastRun uint64
}
```

### Accessors

- `New() *Store` — fresh store with empty maps.
- `NextRunID() string` — monotonic counter, returned as a string. Used by the handler to allocate numeric ids (`"1"`, `"2"`, …). Task ids follow the pattern `"<runID>-<index>"`.
- `CreateRun(r *run.Run, tasks []*task.Task)` — persists the run and all its tasks atomically under the write lock.
- `GetRun(id string) *run.Run` — returns the run or `nil` if missing (read lock).
- `TasksByRun(runID string) []*task.Task` — returns the run's tasks in the order of `run.TaskIDs`, or `nil` if the run doesn't exist.

### Concurrency model

The store's mutex is the cross-goroutine sync point. The scheduler (not yet implemented) will follow a single-writer rule per task: once a task is dispatched, only its worker goroutine mutates it, and the store publishes the final state snapshot. API reads happen under `RLock` and always see a consistent view.

---

## HTTP layer

`server/server.go` exposes the three endpoints and delegates persistence to `store`. Handlers are thin:

- `POST /runs` — binds the JSON body (`scenario`, `count`, `seed`, `max_concurrency`), allocates an id via `store.NextRunID()`, creates the `*run.Run` and `Count` `*task.Task`s with child seeds (`runSeed + index`), persists via `store.CreateRun`, and returns `{run_id, status: "queued"}`. Status code is `202 Accepted` — the run is enqueued, not yet executed.
- `GET /runs/:id` — returns the run, or `404` if missing.
- `GET /runs/:id/tasks` — returns the run's tasks in order, or `404` if the run is missing.

Background execution is **not yet implemented** — `POST /runs` currently only stores the run + tasks and returns `queued`. The scheduler, worker pool, retry logic, and run-level state transitions come next.

---

## Scheduler module

The `scheduler` package (`scheduler/scheduler.go`) executes a run's tasks in the background. It is the only writer of task/run status after `POST /runs` returns.

- **Per-attempt timeout** — each call to `task.Perform` runs under `context.WithTimeout(ctx, attemptTimeout)`. Default `8s`; shorter than the 10s maximum simulated duration so some tasks naturally time out and exercise the retry path.
- **Retries** — `MaxRetries = 1`. The initial attempt plus up to one retry on failure *or* per-attempt timeout. Status transitions: `pending → running → (retrying → running)? → completed | failed`.
- **Parent context** — today no caller cancels the parent `ctx`; handlers pass `context.Background()`. The `ctx.Err()` check is scaffolding for future features (graceful shutdown, `DELETE /runs/:id`, run-level deadlines).
- **Result handling** — `runTaskWithRetry` returns only `bool` (succeeded / failed). The task result string is persisted into the store via `SetTaskResult(id, result)` inside the function and surfaced to clients through `GET /runs/:id/tasks`. Returning the result from the function would be duplicate plumbing with no consumer.
- **Decoupled from the store** — It declares its own tiny `Store` interface (six methods it actually uses) and `*store.Store` satisfies it structurally. This keeps the scheduler testable with a fake and allows the persistence backend to change without touching scheduler code.

---

## How to run the service

### Prerequisites

- Go 1.25+ (see `go.mod`)
- Optional: Docker

### Local

```sh
go run .
```

Then hit the API:

```sh
# create a run
curl -X POST http://localhost:8080/runs \
  -H 'Content-Type: application/json' \
  -d '{"scenario":"demo","count":5,"seed":42,"max_concurrency":3}'

# get run status
curl http://localhost:8080/runs/<run_id>

# list run tasks
curl http://localhost:8080/runs/<run_id>/tasks
```

### Docker

```sh
docker build -t tasks_api .
docker run --rm -p 8080:8080 tasks_api
```

---

## Manual smoke test

With the container (or `go run .`) listening on `:8080`, the following session exercises every endpoint end-to-end. Responses below are verbatim from a real run (`seed=7`).

```sh
curl -s http://localhost:8080/ping
# PONG

#### Failure  
curl -s -X POST http://localhost:8080/runs \
  -H 'Content-Type: application/json' \
  -d '{"scenario":"demo","count":3,"seed":7,"max_concurrency":2}'
```

```json
{
  "run_id": "1",
  "status": "queued"
}
```

Immediately after `POST` the run is already `running`:

```sh
curl -s http://localhost:8080/runs/1
```

```json
{
  "id": "1",
  "scenario": "demo",
  "seed": 7,
  "count": 3,
  "max_concurrency": 2,
  "status": "running",
  "task_ids": ["1-0", "1-1", "1-2"]
}
```

Wait 2–10 seconds and poll again — task `1-2` uses seed `9`, for which `Decide(9).ShouldFail == true`, so both attempts fail and the run aggregates to `failed`:

```sh
curl -s http://localhost:8080/runs/1
```

```json
{
  "id": "1",
  "scenario": "demo",
  "seed": 7,
  "count": 3,
  "max_concurrency": 2,
  "status": "failed",
  "task_ids": ["1-0", "1-1", "1-2"]
}
```

```sh
curl -s http://localhost:8080/runs/1/tasks
```

```json
[
  { "id": "1-0", "seed": 7, "status": "completed", "result": "ok-2226407336114473942" },
  { "id": "1-1", "seed": 8, "status": "completed", "result": "ok-8101624167504651791" },
  { "id": "1-2", "seed": 9, "status": "failed",    "error":  "task 1-2 failed" }
]
```

Because `Decide(seed)` is pure, repeating the request with the same `seed` produces the same results verbatim — the same tasks fail, the same `ok-<n>` values are returned.

#### Success
```sh
curl -s -X POST http://localhost:8080/runs -H 'Content-Type: application/json' -d '{"scenario":"demo","count":2,"seed":7,"max_concurrency":2}'
```

```sh
curl -s http://localhost:8080/runs/2
{"id":"3","scenario":"demo","seed":7,"count":2,"max_concurrency":2,"status":"completed","task_ids":["3-0","3-1"]}%
```
