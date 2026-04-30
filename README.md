# tasks_api

Small Go HTTP service built with Gin.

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
