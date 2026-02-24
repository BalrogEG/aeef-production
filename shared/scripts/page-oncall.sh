#!/usr/bin/env bash
set -euo pipefail

severity="${1:-P2}"
summary="${2:-AEEF production incident}"
component="${3:-aeef-production}"
routing_key="${PAGERDUTY_ROUTING_KEY:-}"

if [[ -z "$routing_key" ]]; then
  echo "PAGERDUTY_ROUTING_KEY is not set" >&2
  exit 1
fi

case "$severity" in
  P1) pd_severity="critical" ;;
  P2) pd_severity="error" ;;
  P3) pd_severity="warning" ;;
  P4) pd_severity="info" ;;
  *) echo "invalid severity: $severity" >&2; exit 1 ;;
esac

payload="$(jq -n --arg rk "$routing_key" --arg sev "$pd_severity" --arg sum "$summary" --arg comp "$component" '{routing_key:$rk,event_action:"trigger",payload:{summary:$sum,severity:$sev,source:$comp,component:$comp}}')"

curl -fsSL -X POST https://events.pagerduty.com/v2/enqueue \
  -H 'Content-Type: application/json' \
  -d "$payload"
