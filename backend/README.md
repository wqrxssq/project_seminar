# Backend

Go services for Квартирник. Domain boundaries are in [`../docs/c4.md`](../docs/c4.md). Code layout and recipes are in [`../.cursor/docs/architecture.md`](../.cursor/docs/architecture.md), and the rules are in [`../AGENTS.md`](../AGENTS.md).

Each process is its own binary and, except `api-gateway`, its own Postgres. The phone talks only to `api-gateway` on port 8080. `content` is the reference service: gateway serves `GET /v1/stories` and `GET /v1/stories/{storyId}` and calls content over gRPC. Those routes need a bearer access JWT. Identity stores users and sessions in Postgres and serves phone OTP login over gRPC. In the local stack `SMS_ADAPTER=log` writes the code to identity logs (`dev sms dispatched`); the public API never returns it. `SMS_ADAPTER=live` posts the OTP to SMS.ru and needs `SMSRU_API_ID`; a missing key fails startup and does not fall back to log. Membership stores sides, owners, tenant generation, and 7×24h invites; passport issues apartment ids and stores rooms and appliances. Billing stores entitlement, unique store receipts, and processed store notifications; local compose sets `STORE_ADAPTER=fake` so a receipt `ok:…` grants Premium for one calendar month without App Store or Google Play accounts. Fake store notifications need `STORE_NOTIFY_SECRET`. Gateway serves apartment create/list/get, rooms/appliances, and appliance replacement through passport, invite (with a share `url`), invite preview by code, accept, owner transfer, co-member removal, and tenant-side closure through membership, `GET /v1/me/entitlement` plus `POST /v1/billing/purchases` and the public store notification posts through billing, meters and monthly readings through metering, object completion plus download through media, calendar tasks and maintenance completion through calendar, monthly payments through payments, the document archive through documents, the Premium history feed through history, and `GET/PATCH /v1/me/notification-preferences` through notification. A reading photo, payment receipt, or document stays uncommitted until the phone PUTs bytes to RustFS and calls `POST /v1/objects/{objectId}/completion`. Receipts and documents accept PDF up to 20 MB; reading photos stay JPEG/PNG. Local compose sets `MEMBERSHIP_STUB_DEBUG=true` so e2e can expire an invite and read tenant generation, `BILLING_STUB_DEBUG=true` so e2e can expire Premium, `CALENDAR_STUB_DEBUG=true` and `NOTIFICATION_STUB_DEBUG=true` so e2e can move the due day, and `PUSH_ADAPTER=fake` so a due push is a log line `dev push dispatched` without Apple or Google accounts. `PUT /v1/me/devices` accepts an optional IANA `timezone`.

Module path: `github.com/wqrxssq/project_seminar/backend`, Go 1.27.

## Layout

```
backend/
  api/openapi.yaml                  external HTTP contract (source for server and client codegen)
  proto/<service>/v1/               gRPC contract (buf)
  cmd/<service>/main.go             one line: process.Main(...)
  internal/platform/                httpserver, grpcx, reqid, process, profile, postgres, telemetry, natsx, idempotency, outbox, inbox, riverx, testkit
  internal/gen/                     generated gRPC stubs
  internal/gateway/                 api-gateway composition root
  internal/<service>/               composition root + internal/{domain,app,adapters}
  migrations/<service>/             golang-migrate up/down pairs
  tests/e2e/                        pytest + schemathesis against the compose stack (uv)
  Dockerfile                        one image recipe, --build-arg SERVICE=<name>
  docker-compose.yml                project name kvartirnik
  sqlc.yaml .golangci.yml .go-arch-lint.yml
```

Processes: `api-gateway`, `identity`, `billing`, `membership`, `passport`, `metering`, `payments`, `documents`, `calendar`, `history`, `media`, `notification`, `content`. `api-gateway` has no Postgres; unsafe retries are stored in the JetStream KV bucket `IDEMPOTENCY`.

## Tools

```bash
brew install golangci-lint sqlc uv lefthook actionlint buf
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

Every process serves `GET /ping` → `200 {"service":"<name>","status":"ok"}` on `LISTEN_ADDR` (default `:8080`). `<binary> healthcheck` probes it; Docker uses this for `HEALTHCHECK`. The phone talks to `api-gateway` on `:8080`: implemented routes include phone login (`POST /v1/auth/codes`, sessions, refresh, logout, `PUT /v1/me/devices`), `GET /v1/stories`, apartment create/list/get, rooms, appliances and replacement, invites, invite preview `GET /v1/invites/{code}`, owner transfer, co-member removal, tenant-side closure, `GET /v1/me/entitlement`, `POST /v1/billing/purchases`, store notification posts, meters, monthly readings, `GET /v1/objects/{objectId}`, `POST /v1/objects/{objectId}/completion`, calendar tasks and maintenance completion, monthly payments, documents, Premium history, notification preferences, and the landlord month board `GET /v1/landlord/apartments` (bearer JWT required). A missing token returns `401` `unauthorized`. Unsafe retries send `Idempotency-Key`: the same key and body replay the stored response, a different body is `422`. `GET /ping`, the public auth posts, and `POST /v1/billing/notifications/app-store` plus `POST /v1/billing/notifications/google-play` stay unauthenticated; fake notifications still need `X-Store-Notify-Secret`. Every response carries `X-Request-ID`. `content`, `identity`, `membership`, `passport`, `billing`, `metering`, `payments`, `documents`, `media`, `calendar`, `history`, and `notification` listen for gRPC on `GRPC_LISTEN_ADDR` (default `:9090`) inside the compose network.

Traces use OpenTelemetry (HTTP, gRPC, pgx, River). JSON logs include `trace_id` when a span is active. Compose does not run a collector: spans are created, export stays off until `OTEL_EXPORTER_OTLP_ENDPOINT` is set. Set `OTEL_TRACES_EXPORTER=console` to print spans to stdout.

| Process | Host port |
|---|---|
| api-gateway | 8080 |
| identity | 18081 |
| billing | 18082 |
| membership | 18083 |
| passport | 18084 |
| metering | 18085 |
| payments | 18086 |
| documents | 18087 |
| calendar | 18088 |
| history | 18089 |
| media | 18090 |
| notification | 18091 |
| content | 18092 |

RustFS stands in for private S3 (MinIO no longer publishes images). It listens on `localhost:9000` (API) and `localhost:9001` (console), with access key `kvartirnik` and secret `kvartirnik-draft`. The compose service is called `s3`. Media creates the `media` bucket at startup. Presigned PUT URLs use `S3_PUBLIC_ENDPOINT` (`http://127.0.0.1:9000`) so a process on the host can upload; media itself talks to `http://s3:9000`.

NATS JetStream is three nodes (`nats-1..3`) on the compose network, without auth, and its ports are not published. `content` writes the platform example event `content.deck.ready` to outbox, River publishes it to stream `EVENTS`, and inbox records the delivery.

Each domain database is its own Postgres 16 container with user and database `<service>` and password `<service>-draft`. These are local draft credentials only.

Compose sets `APP_ENV=local`. Empty `APP_ENV` is also treated as local. `APP_ENV=production` refuses to start if any `*_STUB_DEBUG` is true or if JWT keys, the Postgres password, `OTP_PEPPER`, or S3 keys are the compose draft values.

## Stand (non-dev)

Do not copy compose drafts onto a stand. Set `APP_ENV=production` and supply unique values. This repository does not contain production secrets. Kubernetes manifests are a later reliability item.

| Variable | Who reads it |
|---|---|
| `APP_ENV=production` | every process |
| `JWT_PRIVATE_KEY` | identity (PKCS#8 Ed25519 PEM, not the compose draft) |
| `JWT_PUBLIC_KEY` | api-gateway (matching public PEM, not the compose draft) |
| `OTP_PEPPER` | identity |
| `DATABASE_URL` | every process except api-gateway (password must not be `<service>-draft`) |
| `S3_ACCESS_KEY`, `S3_SECRET_KEY` | media (must not be `kvartirnik` / `kvartirnik-draft`) |
| `BILLING_STUB_DEBUG`, `MEMBERSHIP_STUB_DEBUG`, `CALENDAR_STUB_DEBUG`, `NOTIFICATION_STUB_DEBUG` | leave unset or `false` |

Live SMS, App Store, Google Play, APNs, and FCM credentials stay with the later adapter-on-a-stand items.

## Left for a later pass

See [`../.cursor/plans/roadmap.md`](../.cursor/plans/roadmap.md):

- invite URL, Premium lifetime, SMS adapter, and production profile (R9);
- landlord N+1, calendar sweep, gateway rate limit, e2e volume isolation (R10);
- NATS auth;
- live App Store and Google Play credentials;
- live SMS.ru, APNs, and FCM credentials on a stand.
