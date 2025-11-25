# Portfolio Server

Minimal blogging API built with Go + SQLite. It exposes public endpoints for reading posts and admin-only endpoints for managing them via HTTP basic auth.

## Prerequisites
- Go 1.20 or newer
- SQLite (embedded through `github.com/mattn/go-sqlite3`)

## Getting Started
1. Install dependencies (Go modules handle this automatically on build).
2. Copy the sample config:
   ```
   cp config/sample.yaml config/local.yaml
   ```
   Update the admin credentials and database path as needed.
3. Start the server:
   ```
   go run ./cmd/server
   ```
   The app automatically runs migrations on startup and listens on the port configured under `server.port`.
4. Stop the server with `Ctrl+C`. A graceful shutdown will close the HTTP server and database connections.

## Configuration
- `config/local.yaml` (ignored by git) holds your local settings.
- `config/sample.yaml` documents the expected keys. Point `database.dsn` to the SQLite file you want (the default `./data/app.db` works for development).
- You can override any value via environment variables (see struct tags in `internal/config/config.go`) or by passing `-config /path/to/config.yaml`.

## Running Tests
```
go test ./...
```

## Curl Smoke Tests
- `curltest.md` contains ready-to-run examples for each endpoint (health, public listing, and admin CRUD). Update the admin credentials or IDs inside the snippets before running them.

## API Overview
- `GET /health` simple health check.
- Public posts: `GET /api/posts?limit=&offset=&include_total=` and `GET /api/posts/{slug}`.
- Admin posts (requires Basic Auth): `POST /api/admin/posts`, `PUT /api/admin/posts/{id}`, `DELETE /api/admin/posts/{id}`.

Refer to `curltest.md` or inspect `internal/handler/post_handler.go` for payload examples.

## Production Checklist
- Build a static binary: `go build -o bin/portfolio-server ./cmd/server`.
- Store `config.yaml` outside the repo and point to it via `CONFIG_PATH=/etc/portfolio-server/config.yaml`.
- Use strong admin credentials via environment variables or the config file (`ADMIN_USERNAME`, `ADMIN_PASSWORD`).
- Ensure the OS user running the service can write to the SQLite path defined in `database.dsn`.
- Run the binary behind a reverse proxy/ingress (e.g., Nginx, Caddy) if you need TLS termination.
- Consider systemd or another supervisor. Example unit:
  ```
  [Service]
  Environment="CONFIG_PATH=/etc/portfolio-server/config.yaml"
  ExecStart=/opt/portfolio/bin/portfolio-server
  Restart=on-failure
  ```
- Monitor stdout/stderr logs or pipe them to your logging stack.

