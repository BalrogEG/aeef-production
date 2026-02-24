# ADR 004: Additive Sovereign Overlay Merge Strategy

- Status: Accepted
- Date: 2026-02-24

## Context

Organizations may need to satisfy multiple jurisdictional regimes (for example, regional privacy law plus sector-specific controls). If one overlay can remove controls from the base profile, combined overlays become hard to reason about and unsafe by default.

## Decision

Sovereign overlays are additive only. They may add controls, checks, rules, and evidence requirements, but they may not remove or weaken controls from the base AEEF profile.

## Consequences

- Safer composition of multiple overlays
- Potentially stricter combined profiles requiring explicit exception handling
- Simplified auditability because the base control set remains intact
- Overlay conflicts must be resolved by policy precedence or human review, not automatic deletion
