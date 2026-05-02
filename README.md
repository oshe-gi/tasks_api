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
