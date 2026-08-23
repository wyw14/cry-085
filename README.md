# cry-085

cry-085 is an offline-first Git workflow governance service for engineering teams. It models organizations, repository ownership, versioned workflow templates, branch creation, merge-request review, policy exceptions, migrations, compliance reports, and audit events.

## Architecture

The Go service is split into bounded contexts under `internal/domain`, application use cases under `internal/application`, adapters under `internal/repository` and `internal/platform`, and a Gin HTTP transport under `internal/transport/http`. The default binary uses deterministic in-memory repositories for local demos; the PostgreSQL adapter and versioned SQL migrations define the production persistence boundary.

The Vue 3 workspace in `web/` is self-contained and can be built without a CDN. It uses TypeScript, Vite, Pinia, and Element Plus.

## Run locally

```bash
go mod tidy
go run ./cmd/server
curl http://localhost:8080/healthz
```

The demo seed creates organization `org-demo`, repository `repo-demo`, template `tpl-github`, and users `user-owner`, `user-admin`, and `user-reviewer`. The service listens on `:8080` by default. Configuration values are documented in `.env.example`.

## Run with Docker Compose

```bash
docker compose up --build
```

Compose starts the non-root API container and PostgreSQL. The API remains usable with its local adapter when PostgreSQL is unavailable; production deployments should run `migrations/001_workflow.sql` before enabling a PostgreSQL repository.

## Core workflow

Branches move from `draft` to `ready` to `active` through template-defined transitions. Protected branches reject direct writes. Merge requests move from `draft` to `open` to `review` and finally `merged` only after required reviews and checks pass. Every approval carries the expected version and rejects stale writers.

## API examples

```bash
curl 'http://localhost:8080/api/v1/repositories?organization=org-demo&limit=20'
curl -X POST http://localhost:8080/api/v1/branches -H 'content-type: application/json' \
  -d '{"actor":"user-reviewer","repository":"repo-demo","template":"tpl-github","name":"feature/demo","source":"main"}'
```

All errors include a stable `code`, readable `message`, and `request_id`.

## Verification

```bash
gofmt -w cmd internal tests
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

The repository intentionally avoids external SaaS calls, secrets, runtime database files, and generated build artifacts.
