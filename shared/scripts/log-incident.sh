#!/usr/bin/env bash
set -euo pipefail

severity="${1:-P4}"
incident_type="${2:-general}"
message="${3:-}" 
root="${AEEF_ROOT:-$(pwd)}"
mkdir -p "$root/incidents"

jq -cn --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg sev "$severity" --arg type "$incident_type" --arg msg "$message" '{timestamp:$ts,severity:$sev,type:$type,message:$msg}' >> "$root/incidents/log.jsonl"

echo "logged $severity $incident_type"
