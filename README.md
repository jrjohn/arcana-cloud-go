# Arcana Cloud Go: Enterprise Go Microservices Platform

[![Go Version](.github/badges/go-1-26-00add8-8aa0b6a6.svg)](https://go.dev/)
[![gRPC](.github/badges/grpc-1-86-plus-244c5a-7c5f5499.svg)](https://grpc.io/)
![License](.github/badges/license-mit-blue-svg-fd43213b.svg)

<!-- agent-managed badges START -->
<p align="center">
  <a href="https://arcana.boo/sonarqube/dashboard?id=go-app"><img src=".github/badges/quality-gate-ok-brightgreen-7365c32e.svg" alt="Quality Gate"></a>
  <a href="https://arcana.boo/jenkins/job/go-app-pipeline-mb/job/main/"><img src=".github/badges/build-passing-brightgreen-f2a434e1.svg" alt="Build"></a>
</p>
<!-- agent-managed badges END -->
<!-- arch-rank START -->
<p align="center">
  <img src=".github/badges/arch-qube-100-100-blue-2f391344.svg" alt="arch-qube">
  <img src=".github/badges/grade-a-brightgreen-1f1e6c73.svg" alt="Grade">
  <img src=".github/badges/arch-gate-pass-brightgreen-887cab17.svg" alt="Architecture Gate">
</p>
<!-- arch-rank END -->

## Start here

| Task | Command / rule |
|---|---|
| AI coding agents (Claude Code, Codex, Cursor, Copilot, Gemini) | Read [`AGENTS.md`](AGENTS.md) first — it is the single source of the layering rules. A task is not done until `tools/arch-check.sh` exits 0. |
| New product | `[MODULE=<go module path>] tools/new-app.sh <app-name> <dest-dir>` — copies the full layered skeleton + `AGENTS.md` + checks and installs the git hooks. Do **not** copy individual folders into a new project: the rules and checks would not come along. |
| New feature | `tools/new-feature.sh <FeatureName>` |
| Fresh clone of this repo | Run `tools/install-hooks.sh` once (git does not install hooks on clone). |
| Architecture check | `tools/arch-check.sh` — needs Docker only; pulls the pinned arch-qube image (version in `tools/arch-qube.version`, kept current by Renovate) from public ghcr.io, no login. No Docker: use the `pipx` command in `AGENTS.md`. |
| No CI server needed | Run `tools/arch-check.sh` before every commit/PR (AI agents must run it before reporting done). If you do have CI, wire the same script in. |

## Overview

Enterprise Go cloud platform template (Go 1.26+, Gin, gRPC, fx DI). Every item in the
**Core Features** table below is either wired into the running server and covered by tests,
or explicitly marked *Experimental* with its current state. The machine-checked mapping from
each claim to code and tests is [`docs/readme-claims.yaml`](docs/readme-claims.yaml)
(arch-qube rule `readme-claims`).

No benchmark numbers are published: earlier versions of this README listed latency,
throughput, memory and "1.80x faster gRPC" figures that had no reproducible benchmark behind
them, so they were removed (2026-12-10).

## Deployment Modes

| Mode | Inter-layer protocol | Manifests | Verified by |
|------|----------------------|-----------|-------------|
| **Monolithic** | in-process | `deployment/docker/docker-compose.yaml`, `deployment/kubernetes/deployment.yaml` | unit + integration tests |
| **Layered + gRPC (Docker Compose)** | gRPC | `deployment/docker/docker-compose.layered.yaml`, `deployment/layered/docker-compose-ci-grpc.yml` | CI layered gRPC stage, `tests/integration/layered_grpc_test.go` |
| **Kubernetes layered + gRPC** | gRPC | `deployment/kubernetes/layered/` | CI kind cluster (`deployment/kubernetes/ci/kind-ci-grpc.yaml`) |

`ARCANA_DEPLOYMENT_PROTOCOL=http` is accepted by the config loader, but there is **no HTTP
inter-layer client**: layered mode only works over gRPC. Every inter-layer call carries the
shared secret from `GRPC_SHARED_SECRET` (header `x-internal-auth`); the transport is plaintext
unless you turn on mTLS (see [Inter-layer mTLS](#inter-layer-mtls)).

### Inter-layer mTLS

Off by default (existing deployments keep working unchanged). When on, the gRPC server of each
layer **requires and verifies** a client certificate signed by the configured CA, and the
inter-layer clients present their certificate and verify the server certificate against the
same CA. It runs **alongside** the shared secret: a valid certificate without the right
`GRPC_SHARED_SECRET` is still rejected (`Unauthenticated`).

| Setting | Env var | Meaning |
|---------|---------|---------|
| `grpc.mtls_enabled` | `ARCANA_GRPC_MTLS_ENABLED=true` | turn mTLS on (default `false`) |
| `grpc.cert_file` | `ARCANA_GRPC_CERT_FILE` | this layer's certificate (PEM); used as server cert and as client cert |
| `grpc.key_file` | `ARCANA_GRPC_KEY_FILE` | its private key (PEM) |
| `grpc.ca_file` | `ARCANA_GRPC_CA_FILE` | CA that signs every layer's certificate (PEM) |
| `grpc.server_name` | `ARCANA_GRPC_SERVER_NAME` | name expected in the server certificate (default: the dialled host) |

Set the same five variables on every layer. If mTLS is on and a file cannot be loaded, the
layer refuses to start instead of falling back to plaintext. TLS 1.3 only.

Preparing certificates (example with `openssl`; keep keys out of the repo — mount them from a
Kubernetes Secret / Docker secret):

```bash
# 1. private CA
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 365 \
  -subj "/CN=arcana-internal-ca" -keyout ca.key -out ca.crt
# 2. one cert per layer; it is used for both serverAuth and clientAuth, and its SAN must
#    contain the host name the other layers dial (or set ARCANA_GRPC_SERVER_NAME)
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
  -subj "/CN=arcana-repository" -keyout tls.key -out tls.csr
openssl x509 -req -in tls.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 365 -out tls.crt \
  -extfile <(printf "subjectAltName=DNS:arcana-repository,DNS:arcana-service\nextendedKeyUsage=serverAuth,clientAuth")
```

Behaviour is covered by `internal/di/grpc_mtls_test.go` (valid cert connects; no cert, a cert
from another CA, and an untrusted server cert are all rejected; the shared secret is still
enforced).

### Layered Architecture

```
                    ┌─────────────────────────────────────┐
                    │         External Clients            │
                    └──────────────────┬──────────────────┘
                                       │ HTTP/REST
                    ┌──────────────────▼──────────────────┐
                    │       Controller Layer              │
                    │  (HTTP Handlers, Validation, Auth)  │
                    │           Port: 8080                │
                    └──────────────────┬──────────────────┘
                                       │ gRPC
                    ┌──────────────────▼──────────────────┐
                    │        Service Layer                │
                    │  (Business Logic, JWT, Password)    │
                    │           Port: 9091                │
                    └──────────────────┬──────────────────┘
                                       │ gRPC
                    ┌──────────────────▼──────────────────┐
                    │       Repository Layer              │
                    │         (Data Access, DAO)          │
                    │           Port: 9090                │
                    └──────────────────┬──────────────────┘
                                       │
              ┌────────────────────────┼────────────────────────┐
              │                        │                        │
    ┌─────────▼─────────┐    ┌─────────▼─────────┐    ┌─────────▼─────────┐
    │      MySQL        │    │    PostgreSQL     │    │     MongoDB       │
    │   (GORM DAO)      │    │    (GORM DAO)     │    │   (Mongo DAO)     │
    └───────────────────┘    └───────────────────┘    └───────────────────┘
```

## Core Features

| Category | Features |
|----------|----------|
| **Architecture** | Clean Architecture with 3-layer separation and fx DI |
| **Deployment** | 3 deployment modes: monolithic, layered gRPC (Docker Compose), Kubernetes layered gRPC |
| **Database** | Multi-database DAO (MySQL, PostgreSQL via GORM; MongoDB) selected by config |
| **Protocol** | Dual-protocol: HTTP REST (Gin) + gRPC (Protocol Buffers) |
| **Security** | JWT authentication with access/refresh tokens |
| **Security** | Signing out ends the session: its access and refresh tokens are refused, other devices stay signed in |
| **Security** | bcrypt password hashing |
| **Security** | CORS middleware: only the origins in `ARCANA_SERVER_CORS_ALLOWED_ORIGINS` (comma separated; default none); `*` never allows credentials |
| **Security** | Request validation via Gin binding tags |
| **Security** | Rate limiting: per-client-IP token bucket on `/api/v1`, 429 + `Retry-After` over quota; idle client buckets are evicted after `idle_ttl` (default 10m) (`ARCANA_RESILIENCE_RATE_LIMIT_*`) |
| **Plugins** | Plugin registry REST API (install / enable / disable / uninstall, admin only) |
| **Plugins** | Go native `.so` plugins: started at boot with their routes, middleware and event listeners mounted, stopped on graceful shutdown. Off by default and only in the opt-in image (`Dockerfile.plugins`) or another cgo build; they run in the server process **without a sandbox** ([Native plugins](#native-plugins)) |
| **Plugins** | Plugin hot reload — Experimental: not implemented, Go cannot unload a plugin; `plugin.hot_reload` only logs a warning |
| **Jobs** | Background workers, Redis-backed queues, distributed locking, scheduling |
| **Jobs** | Daily clean-up: deletes refresh tokens that expired more than 30 days ago |
| **Observability** | Structured logging (zap) |
| **Observability** | Health probes `/health` and `/ready`: liveness, and readiness with database and Redis |
| **Observability** | Request ID tracing (`X-Request-ID`) |
| **Observability** | Prometheus metrics at `/metrics` (`http_requests_total`, `http_request_duration_seconds` per route) |
| **Observability** | OpenTelemetry tracing: HTTP server spans + inter-layer gRPC client/server spans with context propagation; off by default (`ARCANA_OBSERVABILITY_TRACING_ENABLED=true`, OTLP exporter) |
| **Resilience** | Circuit breaker + retry on inter-layer gRPC clients: transient codes (Unavailable, DeadlineExceeded, ResourceExhausted, Aborted) are retried with backoff and trip the breaker; business errors do neither (`ARCANA_RESILIENCE_CIRCUIT_BREAKER_*`, `ARCANA_RESILIENCE_RETRY_*`) |
| **Security** | Inter-layer gRPC mTLS (`internal/security/tls/`): server requires and verifies client certs, clients verify the server; off by default (`ARCANA_GRPC_MTLS_ENABLED=true`), alongside the shared secret |

## Database DAO Layer

The flexible DAO layer supports multiple database backends:

```go
// Same interface, different implementations
type UserDAO interface {
    Create(ctx context.Context, user *entity.User) error
    FindByID(ctx context.Context, id uint) (*entity.User, error)
    FindByUsername(ctx context.Context, username string) (*entity.User, error)
    // ... other methods
}

// Switch via config:
// ARCANA_DATABASE_DRIVER=mysql    → GORM MySQL DAO
// ARCANA_DATABASE_DRIVER=postgres → GORM PostgreSQL DAO
// ARCANA_DATABASE_DRIVER=mongodb  → MongoDB DAO
```

## Quick Start

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- protoc (`brew install protobuf` / `apt install protobuf-compiler`): the gRPC code is generated, not in git
- MySQL 8.0+ / PostgreSQL 15+ / MongoDB 7.0+ and Redis 7.0+, or the containers below

### Development

```bash
# Clone the repository
git clone https://github.com/jrjohn/arcana-cloud-go.git
cd arcana-cloud-go

# Install dependencies and generate the gRPC code
make deps

# Secrets, no defaults: at least 32 characters each. Keep them for the next start.
export JWT_SECRET=$(openssl rand -hex 32) GRPC_SHARED_SECRET=$(openssl rand -hex 32)

# Start MySQL and Redis in containers, and tell the server how to log in
docker compose -f deployment/docker/docker-compose.yaml up -d --wait mysql redis
export ARCANA_DATABASE_USER=arcana ARCANA_DATABASE_PASSWORD=arcanapassword

# Run with hot reload; the tables are created at the start
make dev

# Access
# REST API: http://localhost:8080
# gRPC: localhost:9090
```

### Docker Deployments

Both files need the two secrets from above (at least 32 characters each, no defaults). They use the
same ports and container names: stop one before you start the other.

```bash
export JWT_SECRET=$(openssl rand -hex 32) GRPC_SHARED_SECRET=$(openssl rand -hex 32)

# Monolithic mode: http://localhost:8080/health
docker compose -f deployment/docker/docker-compose.yaml up -d
docker compose -f deployment/docker/docker-compose.yaml down

# Layered microservices mode
docker compose -f deployment/docker/docker-compose.layered.yaml up -d
```

### Kubernetes layered mode

The manifests expect the image `arcana-cloud-go:1.0.0` on the nodes, and a Secret:

```bash
docker build -t arcana-cloud-go:1.0.0 .
kind load docker-image arcana-cloud-go:1.0.0     # with kind; other clusters load images their own way

kubectl create namespace arcana-cloud-layered
kubectl -n arcana-cloud-layered create secret generic arcana-cloud-secrets \
  --from-literal=ARCANA_DATABASE_USER=arcana_cloud \
  --from-literal=ARCANA_DATABASE_PASSWORD="$(openssl rand -hex 16)" \
  --from-literal=MYSQL_ROOT_PASSWORD="$(openssl rand -hex 16)" \
  --from-literal=ARCANA_REDIS_PASSWORD= \
  --from-literal=JWT_SECRET="$(openssl rand -hex 32)" \
  --from-literal=GRPC_SHARED_SECRET="$(openssl rand -hex 32)"

kubectl apply -k deployment/kubernetes/layered/
```

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register a new user |
| POST | `/api/v1/auth/login` | Login with credentials |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Logout current session |
| POST | `/api/v1/auth/logout-all` | Logout all sessions of the user |

Each sign-in is a session, stored in `refresh_tokens`:

- **Logout** ends the session of the token in the `Authorization` header: its access token and its
  refresh token are answered 401 from then on. An expired access token can still end its session.
  Other sessions of the user go on; `logout-all` ends them too.
- **Several servers on one database:** the server that handles the logout refuses the tokens at
  once, the others within 5 seconds (each remembers for that long that a session is active).
- **If the database cannot be reached**, nobody is let in on a guess: requests with an access token
  are answered 503, at the latest when those 5 seconds are over, and logging out answers 500.
- **A refresh token works once.** The refreshed tokens belong to the same session.
- **Upgrading from a version without stored sessions:** access tokens issued before are answered
  401; refreshing with the refresh token gives new ones, so nobody has to sign in again. The column
  `session_id` is added at start-up. Upgrade all servers that share a database together.

### Users

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/users` | List all users (Admin) |
| GET | `/api/v1/users/me` | Get current user |
| PUT | `/api/v1/users/me` | Update current user |
| GET | `/api/v1/users/:id` | Get user by ID |

### Plugins

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/plugins` | List all plugins |
| GET | `/api/v1/plugins/:key` | Get a plugin |
| POST | `/api/v1/plugins/install` | Install plugin |
| POST | `/api/v1/plugins/:key/enable` | Enable plugin |
| POST | `/api/v1/plugins/:key/disable` | Disable plugin |
| DELETE | `/api/v1/plugins/:key` | Uninstall plugin |
| * | `/api/v1/ext/<plugin key>/...` | Routes of a running native plugin (access token required) |

All `/api/v1/plugins` endpoints above need the admin role. They change the registry and the
plugin files; running plugins change at the next server start.

### Jobs

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/jobs/dashboard`, `/api/v1/jobs/queues` | Queue statistics |
| POST | `/api/v1/jobs` | Enqueue a job |
| GET, DELETE | `/api/v1/jobs/:id` | Get or cancel a job |
| POST | `/api/v1/jobs/:id/retry` | Retry a failed job |
| GET, DELETE | `/api/v1/jobs/dlq` | List or purge the dead letter queue |
| POST | `/api/v1/jobs/dlq/:id/retry` | Retry a job from the dead letter queue |
| GET | `/api/v1/jobs/scheduled` | Scheduled jobs |

All of them need the admin role. A `cleanup` job (`{"type":"expired_tokens","older_than_days":30}`)
deletes refresh tokens that expired longer ago than that; without an age it is 30 days, and
`"dry_run":true` only counts. The other job types (`email`, `webhook`, `notification`, `report`,
`sync`) are placeholders that write a log entry.

### Health

| Endpoint | Answer |
|----------|--------|
| `/health`, `/health/live` | 200 while the process runs |
| `/ready` | 200 while the database and Redis answer, otherwise 503 with the one that is down |

`/ready` answers within 2 seconds, so give a probe `timeoutSeconds: 3` or more. Each layer checks its
own connections, not the next layer.

## Native plugins

> **A native plugin is not sandboxed.** It is compiled Go code inside the server process, with the
> server's memory, files, network, credentials and database access. Only run plugins whose source
> you trust as much as the server's own.

Native plugins are off by default, and the default images (`Dockerfile`, `Dockerfile.ci`) are static
binaries that cannot load them. `Dockerfile.plugins` builds an image that can, and builds plugins for
it in the same toolchain stage, so Go version, flags and module versions match:

```bash
docker build -f Dockerfile.plugins -t arcana-cloud-go:plugins .
docker build -f Dockerfile.plugins --target plugin -o plugins \
    --build-arg PLUGIN=./internal/plugin/example/hello .                                 # plugins/hello.so
shasum -a 256 plugins/hello.so

# plus the usual database, Redis and secret settings
docker run -v "$PWD/plugins:/app/plugins:ro" -e JWT_SECRET -e GRPC_SHARED_SECRET \
    -e ARCANA_PLUGIN_AUTO_LOAD=true -e ARCANA_PLUGIN_ALLOWED_SHA256=<digest> arcana-cloud-go:plugins
```

Build both from the same commit: Go refuses a plugin whose toolchain, flags or shared packages differ
from the server's, and the server logs the refusal. The container needs a writable temporary directory
that is not mounted `noexec`: the verified copy of each plugin is loaded from there.

Without Docker, use the same Go installation and the same flags (`-race`, `-trimpath`, ...) for both:

```bash
CGO_ENABLED=1 go build -o server ./cmd/server
go build -buildmode=plugin -ldflags=-w -o plugins/hello.so ./internal/plugin/example/hello
export ARCANA_PLUGIN_AUTO_LOAD=true
export ARCANA_PLUGIN_ALLOWED_SHA256=$(shasum -a 256 plugins/hello.so | cut -d' ' -f1)   # comma separated
```

[`internal/plugin/example/hello`](internal/plugin/example/hello/main.go) is a complete sample; the
interfaces are in `internal/plugin/api`, so a plugin's source lives in this module.

- **Integrity:** a file whose digest is not listed is never opened, and an empty list loads nothing.
  This proves the file is the one you approved, not that its code is safe.
- **Registry:** a file installed through the REST API (`<key>.so`) runs only while its registry state
  is `ENABLED`, and only if its digest is listed too. A file the registry does not know is run.
- **Routes** are mounted under `/api/v1/ext/<plugin key>`, so they cannot replace core routes. They
  always require an access token; `AdminOnly` routes also require the admin role.
- **Middleware** runs in front of all `/api/v1` routes (not `/health`, `/ready`, `/metrics`), before
  the core authentication, which still runs.
- **Events:** listeners receive `user.registered` and `user.logged_in`, in order, through a queue of
  100 per plugin. Events that do not fit are dropped and logged; events are not persisted.
- **Failures:** a plugin that cannot be loaded, returns an error, panics or exceeds
  `plugin.call_timeout` (default 5s) while starting is logged and left out; the server starts without
  it. A panic in a route or middleware answers that request with 500, so middleware that panics on
  every request makes `/api/v1` answer 500 until it is removed. Not containable: a panic in a
  goroutine the plugin starts itself, `os.Exit`, and memory or CPU use.
- **Not supported:** hot reload, and the `ServicePlugin`, `ScheduledJobPlugin` and `SSRViewPlugin`
  extension points (a warning is logged).
- **Platforms:** Linux and macOS, with a server built with `CGO_ENABLED=1`. With `auto_load` on, the
  server logs at startup whether its binary can load plugins; one that cannot runs without them.
- **CI:** `scripts/plugin-image-smoke.sh` builds and runs the plugin image with the sample plugin. The
  Jenkins stage "Plugin Image" runs it on pull requests that touch the plugin, wiring or config code,
  the Go dependencies or the image itself.

## Configuration

```yaml
# config/config.yaml or environment variables

# Deployment Mode
ARCANA_DEPLOYMENT_MODE: layered      # monolithic | layered | kubernetes
ARCANA_DEPLOYMENT_LAYER: service     # controller | service | repository
ARCANA_DEPLOYMENT_PROTOCOL: grpc     # grpc | http

# Database (DAO layer auto-selects implementation)
ARCANA_DATABASE_DRIVER: mysql        # mysql | postgres | mongodb
ARCANA_DATABASE_HOST: localhost
ARCANA_DATABASE_PORT: 3306
ARCANA_DATABASE_NAME: arcana_cloud

# gRPC Layer Communication
REPOSITORY_GRPC_HOST: repository-layer
REPOSITORY_GRPC_PORT: 9090
SERVICE_GRPC_HOST: service-layer
SERVICE_GRPC_PORT: 9091
```

## Project Structure

```
arcana-cloud-go/
├── api/proto/                 # gRPC protobuf definitions
├── cmd/server/                # Application entry point
├── config/                    # Configuration files
├── deployment/
│   ├── docker/                # Docker Compose files
│   └── kubernetes/
│       ├── layered/           # Microservice K8s manifests
│       └── *.yaml             # Monolithic K8s manifests
├── internal/
│   ├── config/                # Configuration loading (Viper)
│   ├── controller/
│   │   ├── http/              # Gin HTTP controllers
│   │   └── grpc/              # gRPC service implementations
│   │       ├── repository/    # Repository layer gRPC
│   │       └── service/       # Service layer gRPC
│   ├── di/                    # fx dependency injection
│   ├── domain/
│   │   ├── dao/               # Data Access Objects
│   │   │   ├── gorm/          # MySQL/PostgreSQL DAO
│   │   │   └── mongo/         # MongoDB DAO
│   │   ├── entity/            # Domain entities
│   │   ├── repository/        # Repository interfaces + impl
│   │   └── service/           # Business logic
│   ├── dto/                   # Request/Response DTOs
│   ├── grpc/client/           # gRPC client for layer communication
│   ├── jobs/                  # Background job system
│   ├── middleware/            # HTTP middleware
│   ├── plugin/                # Native plugins: api, manager, mount, example
│   └── security/              # JWT, password hashing
├── pkg/                       # Shared packages
├── tests/integration/         # Integration tests
└── scripts/                   # Utility scripts
```

## Testing

```bash
# Unit tests. Those of the job system need a Redis (TEST_REDIS_ADDR, default localhost:6380)
# and are skipped without one.
make test

# All tests, with the databases in Docker (starts and removes them)
make test-ci

# Only start or remove the databases, to run single tests
make test-env-up
make test-env-down

# Integration tests in Docker: the DAOs on MySQL, PostgreSQL and MongoDB, the job system on
# Redis, and the layered gRPC tiers
make test-integration
```

### Test Summary

Measured 2026-12-28 with the CI command (`Dockerfile.ci` tester stage, which starts a Redis):
**885 top-level tests passed, 0 skipped**, statement coverage **52.4%** (`go tool cover`). The
integration tests (`-tags integration`, `tests/integration/`) are not part of that count; Jenkins runs
them in the "Layered gRPC" stage. In CI a skipped test fails the build (`scripts/ci-test.sh`).

## License

MIT License

## Based On

Go implementation of [arcana-cloud-springboot](https://github.com/jrjohn/arcana-cloud-springboot) enterprise platform.
