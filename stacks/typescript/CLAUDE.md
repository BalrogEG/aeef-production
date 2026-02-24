# AEEF Production Tier — TypeScript Stack

This is the AEEF Production tier TypeScript reference stack (Next.js-style deployment profile) with Dockerized deployment, a 10-stage CI pipeline, drift detection, and Prometheus monitoring integration.

## Key Characteristics

- Multi-stage production Docker build (`docker/Dockerfile`)
- Scheduled drift detection workflow (`.github/workflows/drift.yml`)
- Incident response workflow dispatch (`.github/workflows/incident.yml`)
- Prometheus metrics and health endpoint modules in `src/monitoring/`
- Governance baselines in `.aeef/baselines/`

## Quality Gate Requirements

Before handoff/release, ensure:
- `eslint` passes
- `tsc --noEmit` passes
- unit and integration tests pass
- mutation threshold meets policy
- semgrep/SCA/license checks pass
- provenance artifact generated

## Useful Commands

```bash
npm run build
npm run test
npm run lint
npm run typecheck
node scripts/drift-detect.mjs --category ci --baseline .aeef/baselines/ci-stages.json --current .aeef/baselines/ci-stages.json
node scripts/generate-provenance.mjs --output artifacts/provenance
docker compose up -d
```
