#!/usr/bin/env bash
set -euo pipefail

baseline="${1:-${BASELINE_FILE:-}}"
current="${2:-${CURRENT_FILE:-}}"

if [[ -z "$baseline" || -z "$current" ]]; then
  echo "usage: $0 <baseline-file> <current-file>" >&2
  exit 1
fi

[[ -f "$baseline" && -f "$current" ]] || { echo "baseline/current file missing" >&2; exit 1; }

report_tmp="$(mktemp)"
if diff -u "$baseline" "$current" > "$report_tmp"; then
  jq -n '{drift:false,severityRecommendation:"none",affectedControls:[],summary:"No drift detected"}'
  rm -f "$report_tmp"
  exit 0
fi

changes="$(grep -E '^[+-][^+-]' "$report_tmp" | wc -l | tr -d ' ')"
severity="P4"
if [[ "$changes" -gt 50 ]]; then severity="P2"; elif [[ "$changes" -gt 15 ]]; then severity="P3"; fi

jq -n --arg baseline "$baseline" --arg current "$current" --arg severity "$severity" --argjson changes "$changes" '{drift:true,baseline:$baseline,current:$current,lineChanges:$changes,severityRecommendation:$severity,affectedControls:["PRD-STD-007"],summary:"Configuration drift detected"}'
rm -f "$report_tmp"
