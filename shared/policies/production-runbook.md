# Production Operations Runbook

## Purpose

This runbook defines operational procedures for AEEF Production tier deployments, monitoring, incident response, drift remediation, and sovereign overlay management.

## Deployment Procedure

1. Verify all 10 CI quality gates passed and provenance artifact is attached.
2. Confirm sovereign overlay (`AEEF_OVERLAY`) compliance checks passed for target environment.
3. Execute canary deployment sequence:
   - 1% traffic for 10 minutes
   - 5% traffic for 15 minutes
   - 25% traffic for 20 minutes
   - 100% rollout only after SLO and error-rate checks pass
4. Monitor KPI, trust, and drift dashboards during rollout.
5. Record deployment in `deployments/history.json` with provenance reference.

## Monitoring Checks (Every Release)

- `HighErrorRate` alert is not firing
- `HealthCheckFailing` alert is not firing
- Drift dashboard compliance stays above 95%
- `aeef_quality_gate_seconds` latency trend within normal range
- Pushgateway is reachable for healthcheck metrics

## Incident Response Quick Reference

### P1 (Critical)

- Trigger `./shared/scripts/triage.sh P1 <type>` immediately
- Page on-call and incident commander
- Consider rollback if user impact > 5 minutes
- Open incident bridge and update status page every 15 minutes

### P2 (High)

- Trigger triage, page on-call
- Mitigate within 60 minutes
- Create Jira ticket and assign owner

### P3 (Medium)

- Trigger triage, create ticket
- Mitigate in next sprint or patch window

### P4 (Low)

- Log incident and monitor trend
- Bundle remediation into routine maintenance

## Drift Remediation Procedure

1. Run drift detection workflow or local script for category (`linting`, `ci`, `security`).
2. Assess impact using `assess-drift-impact.sh`.
3. If unauthorized drift is confirmed, restore using `restore-baseline.sh --category <category>`.
4. Open a PR documenting root cause and prevention.
5. Update baseline only after human approval and policy review.

## Agent Governance Procedure

- Suspend agent on trust boundary violation using `suspend-agent.sh <agent-id>`.
- Preserve audit logs, handoff artifacts, and provenance records.
- Security and compliance agents review incident before unsuspension.
- Executive reporting includes violation trend and corrective actions.

## Sovereign Overlay Management

- Base controls are mandatory; overlays add controls only.
- Validate overlay artifacts (`controls.json`, residency config, semgrep rules, CI overrides`) before activation.
- Regional legal owners approve changes to overlay controls.
- Production deployment must match overlay-resident services and backup regions.
