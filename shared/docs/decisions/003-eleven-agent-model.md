# ADR 003: Eleven-Agent Model for Production Tier

- Status: Accepted
- Date: 2026-02-24

## Context

The Transformation tier proved a four-agent baseline (product, developer, QA, security) for teams adopting AEEF. Production environments add responsibilities that are not adequately covered by a four-role model, including compliance operations, platform deployment orchestration, incident response, and executive reporting.

## Decision

The Production tier activates the full eleven-agent model:
product, scrum, architect, developer, QA, security, compliance, platform, dev manager, ops, and executive.

Each agent has an explicit contract, trust level, environment scope, and handoff boundaries.

## Consequences

- Improved separation of duties and traceability
- More handoff artifacts and coordination overhead
- Better alignment to regulated production operating models
- Requires stronger governance automation and dashboards to remain manageable
