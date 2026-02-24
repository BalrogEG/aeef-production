# AEEF Production Tier — Python Stack

This is the AEEF Production tier Python reference stack (FastAPI + Celery) with Dockerized deployment, 10-stage CI, drift detection, and Prometheus-based monitoring integration.

## Key Characteristics

- Multi-stage API and worker Dockerfiles in `docker/`
- CI workflow with security, dependency/license, SBOM, and provenance stages
- Drift detection and incident response GitHub Actions workflows
- Monitoring endpoints and metrics modules in `src/monitoring/`
- Governance baselines in `.aeef/baselines/`

## Quality Gate Requirements

- `ruff check` and `ruff format --check`
- `mypy` strict mode
- unit and integration tests with coverage
- mutation testing threshold
- semgrep, bandit, pip-audit, and license checks
- provenance artifact generation

## Useful Commands

```bash
pytest -q
ruff check .
ruff format --check .
python scripts/drift_detect.py --category ci --baseline .aeef/baselines/ci-stages.json --current .aeef/baselines/ci-stages.json
python scripts/generate_provenance.py --output artifacts/provenance
docker compose up -d
```
