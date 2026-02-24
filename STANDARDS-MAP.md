# Standards Coverage Map — Production Tier

This document maps each file in the aeef-production repository to the AEEF standards it implements.

## Coverage Matrix

| Standard | Description | Implementation Files |
|----------|-------------|---------------------|
| **PRD-STD-001** | AI Tool Inventory | `shared/agent-sdlc/agents/registry.yaml` |
| **PRD-STD-002** | Code Review | `shared/policies/production-runbook.md`, stack CI workflows |
| **PRD-STD-003** | Testing & Coverage | Stack CI `*-test` stages, `tests/integration/`, `tests/load/` |
| **PRD-STD-004** | Security Scanning | Stack CI `sast` + `sca` stages, `.semgrep/` rules |
| **PRD-STD-005** | AI Provenance | Stack `scripts/generate-provenance.*`, CI provenance stage |
| **PRD-STD-006** | AI Coding Standards | Stack `CLAUDE.md` files, agent contracts |
| **PRD-STD-007** | Quality Gates | Stack CI quality-gate jobs, `shared/monitoring/rules/` |
| **PRD-STD-008** | Dependency & License | Stack CI `sca-license` stages, `sbom` generation |
| **PRD-STD-009** | AI Agent Governance | `shared/agent-sdlc/` (11 agents, contracts, handoffs) |
| **PRD-STD-010** | AI Product Safety | `shared/monitoring/dashboards/aeef-trust.json`, `shared/scripts/suspend-agent.sh` |
| **PRD-STD-011** | Model & Data Governance | `shared/schemas/`, provenance records |
| **PRD-STD-012** | Inference Reliability | `shared/monitoring/`, SLO alert rules, rollback automation |
| **PRD-STD-013** | Multi-Tenant Governance | Docker Compose service isolation, agent environment scoping |
| **PRD-STD-014** | Privacy & Data Rights | `shared/overlays/*/data-residency.json`, consent controls |
| **PRD-STD-015** | Multilingual AI Quality | Overlay language support requirements |
| **PRD-STD-016** | Channel-Specific Governance | Overlay jurisdiction controls |

## Per-Component Breakdown

### Monitoring Stack (`shared/monitoring/`)

| File | Standards |
|------|----------|
| `docker-compose.monitoring.yml` | PRD-STD-010, 012 |
| `prometheus.yml` | PRD-STD-012 |
| `alertmanager.yml` | PRD-STD-010, 012 |
| `dashboards/aeef-kpi.json` | PRD-STD-007, 010 |
| `dashboards/aeef-trust.json` | PRD-STD-009, 010 |
| `dashboards/aeef-drift.json` | PRD-STD-007, 010 |
| `rules/aeef-alerts.yml` | PRD-STD-007, 010, 012 |
| `healthcheck/` | PRD-STD-007, 010 |

### Incident Response (`shared/scripts/`)

| File | Standards |
|------|----------|
| `triage.sh` | PRD-STD-010 |
| `rollback.sh` | PRD-STD-010, 012 |
| `create-incident.sh` | PRD-STD-010 |
| `suspend-agent.sh` | PRD-STD-009, 010 |
| `isolate-affected-services.sh` | PRD-STD-004, 010 |
| `restore-baseline.sh` | PRD-STD-007 |

### Sovereign Overlays (`shared/overlays/`)

| Overlay | Standards |
|---------|----------|
| `ksa/` | PRD-STD-014, 015, 016 + PDPL, NCA ECC, SAMA CSF |
| `uae/` | PRD-STD-014, 015, 016 + Federal DPL, ADGM, DIFC |
| `egypt/` | PRD-STD-014, 016 + Egypt PDPL |
| `eu/` | PRD-STD-014, 016 + EU AI Act, GDPR |

### Agent SDLC (`shared/agent-sdlc/`)

| File | Standards |
|------|----------|
| `agents/registry.yaml` | PRD-STD-001, 009 |
| `contracts/*.yaml` | PRD-STD-009, 010 |
| `prompts/*.md` | PRD-STD-006, 009 |
| `handoffs/*.md` | PRD-STD-009 |

### Per-Stack Production Files

Each stack (TypeScript, Python, Go) maps to:

| Component | Standards |
|-----------|----------|
| `docker/Dockerfile` | PRD-STD-012 (production hardening) |
| `.github/workflows/ci.yml` | PRD-STD-002–008 (full pipeline) |
| `.github/workflows/drift.yml` | PRD-STD-007, 010 |
| `.github/workflows/incident.yml` | PRD-STD-010 |
| `src/monitoring/metrics.*` | PRD-STD-010, 012 |
| `src/monitoring/health.*` | PRD-STD-012 |
| `tests/integration/` | PRD-STD-003 |
| `tests/load/` | PRD-STD-003, 012 |
| `.aeef/baselines/` | PRD-STD-007 |

## Maturity Level

This repository targets **AEEF Maturity Level 4–5** (Managed → AI-First).

For Level 3–4 (Defined → Managed), see [aeef-transform](https://github.com/BalrogEG/aeef-transform).
