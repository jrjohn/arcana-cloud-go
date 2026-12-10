# Arcana Cloud Go: Enterprise Go Microservices Platform

[![Go Version](.github/badges/go-1-26-00add8-8aa0b6a6.svg)](https://go.dev/)
[![gRPC](.github/badges/grpc-1-85-244c5a-a6c77edc.svg)](https://grpc.io/)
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
inter-layer client**: layered mode only works over gRPC. Inter-layer gRPC is plaintext
(mTLS code exists but is not wired — see Experimental below), so run the layers on a private
network.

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
| **Security** | bcrypt password hashing |
| **Security** | CORS middleware |
| **Security** | Request validation via Gin binding tags |
| **Security** | Rate limiting — Experimental: `internal/resilience` has a limiter with tests, but no middleware uses it; no request is rate limited |
| **Plugins** | Plugin registry REST API (install / enable / disable / uninstall, admin only) |
| **Plugins** | Go native `.so` plugin loading — Experimental: plugins are loaded at boot when `plugin.auto_load` is set, but never started and their extension points (routes, middleware, events) are not mounted; hot-reload is not implemented |
| **SSR** | Server-side rendering endpoints — Experimental: no JavaScript engine is embedded; `/api/v1/ssr` returns placeholder HTML (cached) |
| **Jobs** | Background workers, Redis-backed queues, distributed locking, scheduling |
| **Observability** | Structured logging (zap) |
| **Observability** | Health probes `/health` and `/ready` |
| **Observability** | Request ID tracing (`X-Request-ID`) |
| **Experimental** | mTLS (`internal/security/tls/`) — Experimental: code + no callers; inter-layer gRPC is plaintext |
| **Experimental** | Circuit breaker / retry (`internal/resilience/`) — Experimental: unit-tested, not used by any client |
| **Experimental** | OpenTelemetry tracing (`internal/observability/`) — Experimental: no tracer provider is initialised |
| **Experimental** | Config server (`internal/configserver/`) — Experimental: not started by the server |
| **Experimental** | GraphQL gateway (`internal/controller/graphql/`) — Experimental: no route registered |
| **Experimental** | WebSocket hub (`internal/websocket/`) — Experimental: no `/ws` route registered |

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
- MySQL 8.0+ / PostgreSQL 15+ / MongoDB 7.0+
- Redis 7.0+
- protoc (for gRPC code generation)

### Development

```bash
# Clone the repository
git clone https://github.com/jrjohn/arcana-cloud-go.git
cd arcana-cloud-go

# Install dependencies
make deps

# Run with hot reload
make dev

# Access
# REST API: http://localhost:8080
# gRPC: localhost:9090
```

### Docker Deployments

```bash
# Monolithic mode
docker compose -f deployment/docker/docker-compose.yaml up -d

# Layered microservices mode
docker compose -f deployment/docker/docker-compose.layered.yaml up -d

# Kubernetes layered mode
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
| POST | `/api/v1/plugins/install` | Install plugin |
| POST | `/api/v1/plugins/:key/enable` | Enable plugin |
| DELETE | `/api/v1/plugins/:key` | Uninstall plugin |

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
│   ├── plugin/                # Plugin system
│   └── security/              # JWT, password hashing
├── pkg/                       # Shared packages
├── tests/integration/         # Integration tests
└── scripts/                   # Utility scripts
```

## Testing

```bash
# Unit tests (what CI runs: go test -tags '!integration' ./...)
make test

# Integration tests (MySQL / PostgreSQL / MongoDB / Redis via docker compose)
make test-integration

# Docker-based layered test
docker compose -f docker-compose.layered.test.yml up test-runner-layered
```

### Test Summary

Measured 2026-12-10 with the CI command (`Dockerfile.ci` tester stage):
**712 top-level tests passed, 80 skipped** (skips need a live Redis / database), statement
coverage **37.2%** (`go tool cover`). Integration tests (`-tags integration`, `tests/integration/`)
are not part of that count.

## License

MIT License

## Based On

Go implementation of [arcana-cloud-springboot](https://github.com/jrjohn/arcana-cloud-springboot) enterprise platform.
