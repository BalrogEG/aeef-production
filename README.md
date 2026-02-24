# aeef-production

[![Release](https://img.shields.io/github/v/release/BalrogEG/aeef-production?display_name=tag)](https://github.com/BalrogEG/aeef-production/releases)

**AEEF Production Tier Reference Implementation** — Enterprise-grade governance with monitoring, drift detection, incident response, sovereign compliance overlays, and full 11-agent orchestration.

## What This Is

This repository is the Tier 3 (Production) reference implementation of the [AI Engineering Excellence Framework (AEEF)](https://aeef.ai). It builds on the [Transformation tier](https://github.com/BalrogEG/aeef-transform) by adding:

- **Monitoring stack** — Grafana dashboards, Prometheus metrics, AlertManager routing
- **Drift detection** — Scheduled checks comparing live config against governance baselines
- **Incident response automation** — Triage, rollback, alert routing, incident records
- **Sovereign compliance overlays** — KSA, UAE, Egypt, EU jurisdiction-specific controls
- **Full 11-agent SDLC** — Complete agent orchestration model with contracts and handoffs
- **Production Docker configs** — Multi-stage builds, security hardening, health checks
- **10-stage CI pipelines** — Extends Transformation 7-stage to include integration tests, SBOM, attestation

## Architecture

```
aeef-production/
├── shared/                    # Cross-stack shared infrastructure
│   ├── monitoring/            # Grafana + Prometheus + AlertManager
│   ├── scripts/               # Incident response automation
│   ├── overlays/              # Sovereign compliance (KSA, UAE, Egypt, EU)
│   ├── agent-sdlc/            # 11-agent registry, contracts, prompts, handoffs
│   ├── schemas/               # JSON schemas for incidents, deployments, overlays
│   ├── policies/              # Production runbook, deployment policy
│   └── docs/decisions/        # Architecture decision records
├── stacks/
│   ├── typescript/            # Next.js + Docker + 10-stage CI + monitoring
│   ├── python/                # FastAPI + Celery + Docker + 10-stage CI
│   └── go/                    # Chi + gRPC + Docker + 10-stage CI
├── README.md
├── LICENSE
└── STANDARDS-MAP.md
```

## Prerequisites

- Docker and Docker Compose v2
- GitHub CLI (`gh`) for CI workflow dispatch
- `jq` for JSON processing in scripts

## Quick Start

### 1. Deploy the Monitoring Stack

```bash
cd shared/monitoring
docker compose -f docker-compose.monitoring.yml up -d
```

Access:
- **Grafana**: http://localhost:3001 (admin / `$GRAFANA_ADMIN_PASSWORD`)
- **Prometheus**: http://localhost:9090
- **AlertManager**: http://localhost:9093

### 2. Choose a Language Stack

```bash
# TypeScript (Next.js)
cd stacks/typescript
docker compose up -d

# Python (FastAPI + Celery)
cd stacks/python
docker compose up -d

# Go (Chi + gRPC)
cd stacks/go
docker compose up -d
```

### 3. Activate a Sovereign Overlay

```bash
# Set the AEEF_OVERLAY environment variable
export AEEF_OVERLAY=ksa    # or uae, egypt, eu

# Multiple overlays can be combined
export AEEF_OVERLAY=ksa,eu
```

## Monitoring Stack

The monitoring stack provides three pre-built Grafana dashboards:

| Dashboard | Description | Key Metrics |
|-----------|-------------|------------|
| **AEEF KPI** | Development velocity and quality | AI contribution ratio, PR cycle time, coverage trend |
| **AEEF Trust** | Agent governance health | Trust boundary violations, human override rate, escalation frequency |
| **AEEF Drift** | Configuration compliance | Drift events by category, baseline compliance %, remediation status |

## 11-Agent SDLC Model

The production tier activates the full 11-agent orchestration model:

| Agent | Role | Trust Level | Environments |
|-------|------|-------------|-------------|
| Product | Requirements, prioritization | Supervised | Development |
| Scrum | Sprint planning, standups | Supervised | Development |
| Architect | Design decisions, ADRs | Supervised | Dev, Staging |
| Developer | Code generation, refactoring | Supervised | Dev, Staging |
| QA | Test execution, coverage | Supervised | Dev, Staging |
| Security | SAST, SCA, secret detection | Autonomous | All |
| Compliance | Policy validation, audit | Autonomous | All |
| Platform | Infrastructure, deployment | Supervised | Staging, Prod |
| DevMgr | Velocity, capacity planning | Supervised | Development |
| Ops | Monitoring, incident response | Autonomous | Production |
| Executive | KPI dashboards, reports | Supervised | Reporting |

## Sovereign Compliance Overlays

| Overlay | Regulations | Key Controls |
|---------|------------|-------------|
| **KSA** | PDPL, NCA ECC, SAMA CSF, SDAIA | Data residency, consent management, 5-year audit trail |
| **UAE** | Federal DPL, ADGM, DIFC | Processing registration, transparency labels, free zone compliance |
| **Egypt** | Egypt PDPL | Data protection, cross-border transfer authorization |
| **EU** | EU AI Act, GDPR | Risk classification, conformity assessment, DPIA |

## Incident Response

Automated incident response scripts handle:

| Incident Type | Auto-Response |
|--------------|---------------|
| Configuration drift | Impact assessment, baseline restoration |
| Security vulnerability | Service isolation, emergency patching |
| Agent trust violation | Agent suspension, audit extraction |
| Deployment failure | Automatic rollback to last known good |

```bash
# Triage an incident
./shared/scripts/triage.sh P1 security

# Manual rollback
./shared/scripts/rollback.sh --to-last-known-good

# Restore drifted config
./shared/scripts/restore-baseline.sh --category linting
```

## CI Pipeline (10 Stages)

Each stack includes a 10-stage CI pipeline extending the Transformation tier:

```
lint → typecheck → unit-test → mutation → integration-test →
SAST → SCA+license → SBOM → schema-validate → provenance
```

Additional CI workflows:
- **Drift detection** — Scheduled every 6 hours
- **Incident response** — Manual dispatch for automated triage

## AEEF Maturity

This repository targets **AEEF Maturity Level 4–5** (Managed → AI-First).

| Tier | Maturity | Repository |
|------|----------|------------|
| Quick Start | Level 1–2 | [aeef-quickstart](https://github.com/BalrogEG/aeef-quickstart) |
| Transformation | Level 3–4 | [aeef-transform](https://github.com/BalrogEG/aeef-transform) |
| **Production** | **Level 4–5** | **This repository** |
| Config Packs | All levels | [aeef-config-packs](https://github.com/BalrogEG/aeef-config-packs) |
| CLI Wrapper | All levels | [aeef-cli](https://github.com/BalrogEG/aeef-cli) |

## Documentation

Full documentation at [aeef.ai/reference-implementations/production-tier/](https://aeef.ai/reference-implementations/production-tier/)

## License

Apache 2.0 — see [LICENSE](./LICENSE)
