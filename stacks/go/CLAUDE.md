# AEEF Production Tier – Go Stack

This is the **AEEF Production tier** reference implementation for Go, built with
**Chi** (HTTP router) and **gRPC** (inter-service communication). It demonstrates
the complete AEEF governance framework applied to a production-grade Go service.

## Architecture

- **HTTP API** served via Chi on port 8080
- **gRPC services** on port 9090 with the AEEF unary interceptor
- **Scratch-based Docker images** – multi-stage build producing a minimal,
  distroless binary with no shell or OS layer (see `docker/Dockerfile`)
- **PostgreSQL 16** for persistence, **Redis 7** for caching and job queues

## CI Pipeline (10-Stage)

The `.github/workflows/ci.yml` enforces all 10 AEEF quality gates:

| Stage | Tool | Purpose |
|-------|------|---------|
| 1 | golangci-lint | Static analysis with full AEEF linter set |
| 2 | go vet | Go standard vet checks |
| 3 | go test -race | Unit tests with race detector and coverage |
| 4 | go-mutesting | Mutation testing for test quality |
| 5 | go test -tags=integration | Integration tests with Postgres and Redis |
| 6 | govulncheck | Known vulnerability scanning |
| 7 | go-licenses | License compliance verification |
| 8 | cyclonedx-gomod | SBOM generation (CycloneDX) |
| 9 | validate-schemas | AEEF schema validation |
| 10 | generate-provenance | Build provenance record |

A final **quality-gate** job blocks merge if any stage fails.

## Monitoring

- **Prometheus metrics** exposed at `/metrics` on port 9090 via `internal/monitoring/metrics.go`
  - `aeef_ai_contributions_total` – tracks AI-assisted code contributions by tool and agent role
  - `aeef_quality_gate_seconds` – histogram of quality gate check durations
- **Health checks** at `/healthz` via `internal/monitoring/health.go`
  - Reports database, Redis, and AEEF framework status

## gRPC Governance

The AEEF unary interceptor (`internal/grpc/interceptor.go`) applies to every RPC:
- Extracts and logs the `x-aeef-agent-id` metadata header
- Enforces per-method token-bucket rate limiting
- Returns `codes.ResourceExhausted` when limits are exceeded

## Drift Detection

The `scripts/drift-detect/main.go` tool compares live configuration against AEEF
baselines (`.aeef/baselines/`). The `.github/workflows/drift.yml` cron runs every
6 hours checking:
- golangci-lint configuration drift
- go.mod dependency drift
- Semgrep rules drift

Alerts are sent to Slack when drift is detected.

## Key Directories

```
stacks/go/
  cmd/grpc-server/     gRPC server entrypoint
  internal/
    grpc/              AEEF gRPC interceptor
    monitoring/        Prometheus metrics and health checks
  scripts/
    drift-detect/      Configuration drift detection tool
    generate-provenance.go  Build provenance generator
  tests/
    integration/       Integration tests (build tag: integration)
    load/              k6 load tests (p95 < 200ms, error rate < 1%)
  docker/              Production and development Dockerfiles
  .aeef/baselines/     Drift detection baselines
  .github/workflows/   CI, drift detection, and incident response
```

## Running Locally

```bash
# Full stack with Docker Compose
docker compose up --build

# Development with hot reload
docker compose -f docker-compose.yml up --build api-dev

# Run tests
go test ./...
go test -tags=integration ./tests/integration/...

# Load test
k6 run tests/load/api-load.js

# Drift detection
go run scripts/drift-detect/main.go \
  --category=golangci-lint \
  --baseline=.aeef/baselines/golangci.json \
  --current=.golangci.yml
```

## Sovereign Overlays

Set `AEEF_OVERLAY` to apply regional compliance overlays:
- `ksa` – KSA NCA/SDAIA compliance
- `uae` – UAE AI governance
- `egypt` – Egypt PDPL
- `eu` – EU AI Act
