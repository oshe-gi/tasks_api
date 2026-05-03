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
