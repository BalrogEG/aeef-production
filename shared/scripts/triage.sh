#!/usr/bin/env bash
set -euo pipefail

severity="${1:-}"
incident_type="${2:-}"
description="${3:-${INCIDENT_DESCRIPTION:-}}"

[[ -n "$severity" && -n "$incident_type" ]] || { echo "usage: $0 <P1|P2|P3|P4> <type> [description]" >&2; exit 1; }
case "$severity" in P1|P2|P3|P4) ;; *) echo "invalid severity" >&2; exit 1 ;; esac

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
incident_file="$($script_dir/create-incident.sh "$severity" "$incident_type" "$description")"

case "$incident_type" in
  drift)
    "$script_dir/assess-drift-impact.sh" "${BASELINE_FILE:-/dev/null}" "${CURRENT_FILE:-/dev/null}" || true
    ;;
  security)
    [[ -n "${AFFECTED_SERVICES:-}" ]] && "$script_dir/isolate-affected-services.sh" "$AFFECTED_SERVICES" || true
    ;;
  agent-violation)
    [[ -n "${AGENT_ID:-}" ]] && "$script_dir/suspend-agent.sh" "$AGENT_ID" || true
    ;;
  deployment-failure)
    :
    ;;
  data-breach|quality-degradation)
    :
    ;;
esac

case "$severity" in
  P1)
    "$script_dir/page-oncall.sh" "$severity" "${incident_type}: ${description:-AEEF incident}" || true
    "$script_dir/rollback.sh" --to-last-known-good || true
    ;;
  P2)
    "$script_dir/page-oncall.sh" "$severity" "${incident_type}: ${description:-AEEF incident}" || true
    ;;
  P3)
    "$script_dir/create-ticket.sh" "$severity" "${incident_type}: ${description:-AEEF incident}" "${description:-Automated triage}" || true
    ;;
  P4)
    "$script_dir/log-incident.sh" "$severity" "$incident_type" "${description:-Low severity incident}" || true
    ;;
esac

echo "triage complete: $incident_file"
