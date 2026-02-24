# Handoff: Platform Agent → Ops Agent

## Trigger
Deployment rollout has started or completed and operational monitoring ownership transfers to ops.

## Required Context
- Deployment plan and current rollout stage
- Environment configuration and feature flags
- Rollback target and rollback procedure
- Monitoring dashboards and alert thresholds

## Validation
- Pre-conditions: deployment approved, telemetry and alerts active
- Post-conditions: ops confirms monitoring coverage and runbook readiness

## Template
- Release identifier:
- Rollout status:
- Runtime configuration:
- Rollback target:
- Alert/watch list:
