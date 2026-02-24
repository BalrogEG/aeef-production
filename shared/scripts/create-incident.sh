#!/usr/bin/env bash
set -euo pipefail

severity="${1:-}"
incident_type="${2:-}"
description="${3:-${INCIDENT_DESCRIPTION:-}}"

if [[ -z "$severity" || -z "$incident_type" ]]; then
  echo "usage: $0 <P1|P2|P3|P4> <type> [description]" >&2
  exit 1
fi

case "$severity" in P1|P2|P3|P4) ;; *) echo "invalid severity: $severity" >&2; exit 1;; esac

root="${AEEF_ROOT:-$(pwd)}"
inc_dir="$root/incidents"
mkdir -p "$inc_dir"

ts="$(date -u +%Y%m%dT%H%M%SZ)"
iso="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
incident_id="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen 2>/dev/null || echo "$ts-$severity")"
out="$inc_dir/${ts}-${incident_type}.json"

jq -n \
  --arg incidentId "$incident_id" \
  --arg severity "$severity" \
  --arg type "$incident_type" \
  --arg detectedAt "$iso" \
  --arg status "open" \
  --arg description "$description" \
  '{incidentId:$incidentId,severity:$severity,type:$type,detectedAt:$detectedAt,status:$status,description:$description,affectedServices:[],actionsTaken:[]}' > "$out"

echo "$out"
