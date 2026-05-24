# Pulseflow

A lightweight **background job API** built with [Gin](https://github.com/gin-gonic/gin) and Go **goroutines**. Submit jobs over HTTP; a configurable worker pool processes them concurrently from a buffered channel queue.

## Features

- **REST API** — create jobs, poll status, view queue stats
- **Worker pool** — N goroutines consuming job IDs from a channel
- **Job types** — `echo`, `hash` (SHA-256), `sleep` (simulate slow work)
- **Graceful shutdown** — SIGINT/SIGTERM drains HTTP server and workers
- **Background janitor** — goroutine purges completed jobs older than 1 hour

## Quick start

```bash
cd pulseflow
go mod download
go run ./cmd/server
```

Server listens on `http://localhost:8080` by default.

### Environment

| Variable     | Default | Description              |
|-------------|---------|--------------------------|
| `PORT`      | `8080`  | HTTP listen port         |
| `WORKERS`   | `4`     | Worker goroutine count   |
| `QUEUE_SIZE`| `128`   | Buffered job queue size  |
| `GIN_MODE`  | —       | Set to `debug` for verbose Gin logs |

## API

### Health

```bash
curl http://localhost:8080/health
```

### Create a job

```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"hash","payload":"hello pulseflow"}'
```

Response (`202 Accepted`):

```json
{
  "id": "...",
  "type": "hash",
  "payload": "hello pulseflow",
  "status": "queued",
  "created_at": "..."
}
```

### Get job status

```bash
curl http://localhost:8080/api/v1/jobs/<id>
```

### Stats

```bash
curl http://localhost:8080/api/v1/stats
```

## Job types

| Type   | Payload              | Result                          |
|--------|----------------------|---------------------------------|
| `echo` | any string           | same string                     |
| `hash` | string to hash       | SHA-256 hex digest              |
| `sleep`| milliseconds (0–30000)| confirms sleep duration        |

## Project layout

```
cmd/server/          entrypoint
internal/api/        Gin handlers & routes
internal/worker/     goroutine pool & job execution
internal/store/      in-memory job store (mutex-protected)
internal/models/     domain types
```

## License

MIT
