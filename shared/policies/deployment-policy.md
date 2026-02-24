# Deployment Approval Policy

## Scope

Applies to all staging and production deployments in the AEEF Production tier reference stacks.

## Approval Matrix

| Environment | Required Approvers |
|-------------|--------------------|
| Development | Team lead (optional for hotfixes) |
| Staging | Tech lead + QA lead |
| Production | Platform owner + Ops on-call + Compliance approver (if regulated scope) |

## Required Gates Before Deployment

- Lint / static analysis passes
- Type checking passes (or equivalent language checks)
- Unit, integration, and mutation thresholds pass
- SAST and SCA/license checks pass
- SBOM generated and attached
- Provenance artifact generated and signed (or queued for attestation)
- Schema validation passes
- Overlay-specific CI overrides pass

## Canary Rollout Thresholds

1. **1%**: error rate < 1%, p95 latency < 200ms, no critical alerts for 10 min
2. **5%**: error rate < 1%, p95 latency < 250ms, no compliance drift alerts for 15 min
3. **25%**: error rate < 2%, p95 latency < 300ms, no trust boundary violations for 20 min
4. **100%**: full rollout only after human approval checkpoint

## Rollback Triggers

Immediate rollback is required when any of the following occurs:

- Critical (`P1`) incident triggered by deployment
- Error rate exceeds 5% for 5 consecutive minutes
- Health endpoint returns degraded for 3 consecutive checks
- Security control disabled or drift detected in production
- Sovereign overlay compliance failure (data residency or transparency gate)

## Rollback Procedure

Use `./shared/scripts/rollback.sh --to-last-known-good` unless a specific commit is approved by the incident commander.

## Sovereign Compliance Verification

Before production rollout:

- Confirm `AEEF_OVERLAY` matches target jurisdiction(s)
- Validate regional deployment configuration against overlay residency rules
- Attach compliance evidence to release record
- Confirm cross-border transfer approvals where applicable
