# Backend

Go services for Квартирник. Domain boundaries are in [`../docs/c4.md`](../docs/c4.md). Code layout and recipes are in [`../.cursor/docs/architecture.md`](../.cursor/docs/architecture.md), and the rules are in [`../AGENTS.md`](../AGENTS.md).

Each process is its own binary and, except `api-gateway`, its own Postgres. The phone talks only to `api-gateway`. That routing is not implemented yet. `content` is the reference service: it serves `GET /v1/stories` and `GET /v1/stories/{storyId}` directly.

Module path: `github.com/wqrxssq/project_seminar/backend`, Go 1.27.

## Layout

```
backend/
  api/openapi.yaml                  external HTTP contract (source for server and client codegen)
  cmd/<service>/main.go             one line: process.Main(...)
  internal/platform/                httpserver, process, postgres, testkit
  internal/<service>/               composition root + internal/{domain,app,adapters}
  migrations/<service>/             golang-migrate up/down pairs
  tests/e2e/                        pytest + schemathesis against the compose stack (uv)
  Dockerfile                        one image recipe, --build-arg SERVICE=<name>
  docker-compose.yml                project name kvartirnik
  sqlc.yaml .golangci.yml .go-arch-lint.yml
```

Processes: `api-gateway`, `identity`, `billing`, `membership`, `passport`, `metering`, `payments`, `documents`, `calendar`, `history`, `media`, `notification`, `content`.

## Tools

```bash
brew install golangci-lint sqlc uv lefthook actionlint
lefthook install   # from the repo root, once per clone
```

Docker is required for integration tests, the stack, and e2e.

## Commands

From this directory:

```bash
make check             # generate, fmt-check, lint, arch, unit tests: before every commit
make test-integration  # + testcontainers Postgres
make up migrate ping   # build images, start the stack (--wait), apply migrations, ping all
make e2e               # pytest + schemathesis against the running stack
make check-all         # all of the above: before a PR
make down              # stop; wipe data with: docker compose -p kvartirnik down -v
```

### What answers

Every process serves `GET /ping` → `200 {"service":"<name>","status":"ok"}` on `LISTEN_ADDR` (default `:8080`). `<binary> healthcheck` probes it; Docker uses this for `HEALTHCHECK`. `content` also serves the stories from its Postgres.

| Process | Host port |
|---|---|
| api-gateway | 8080 |
| identity | 8081 |
| billing | 8082 |
| membership | 8083 |
| passport | 8084 |
| metering | 8085 |
| payments | 8086 |
| documents | 8087 |
| calendar | 8088 |
| history | 8089 |
| media | 8090 |
| notification | 8091 |
| content | 8092 |

RustFS stands in for private S3 (MinIO no longer publishes images). It listens on `localhost:9000` (API) and `localhost:9001` (console), with access key `kvartirnik` and secret `kvartirnik-draft`. The compose service is called `s3`. The `media` bucket is not created yet.

NATS JetStream is three nodes (`nats-1..3`) on the compose network, without auth, and its ports are not published.

Each domain database is its own Postgres 16 container with user and database `<service>` and password `<service>-draft`. These are local draft credentials only.

## Left for a later pass

See [`../.cursor/plans/roadmap.md`](../.cursor/plans/roadmap.md):

- gateway routing;
- gRPC;
- JWT and `Idempotency-Key`;
- River with outbox and inbox;
- the domain tables;
- NATS auth;
- presigned upload;
- store, push, and SMS clients.
