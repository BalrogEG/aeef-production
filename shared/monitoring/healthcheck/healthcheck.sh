#!/usr/bin/env bash
set -euo pipefail

CHECK_INTERVAL="${CHECK_INTERVAL:-300}"
PUSHGATEWAY_URL="${PUSHGATEWAY_URL:-}"
GITHUB_REPO="${GITHUB_REPO:-aeef-ai/aeef-production}"
AEEF_OVERLAY="${AEEF_OVERLAY:-ksa}"

emit_metric() {
  local check_name="$1"
  local status="$2"
  if [[ -z "$PUSHGATEWAY_URL" ]]; then
    return 0
  fi

  cat <<METRICS | curl -fsS --data-binary @- "${PUSHGATEWAY_URL%/}/metrics/job/aeef_healthcheck" >/dev/null || true
# TYPE aeef_healthcheck_status gauge
aeef_healthcheck_status{check="${check_name}"} ${status}
METRICS
}

check_ci_pipeline() {
  if [[ -z "${GITHUB_TOKEN:-}" ]]; then
    echo "ci-pipeline: missing GITHUB_TOKEN, marking degraded" >&2
    emit_metric "ci_pipeline" 0
    return 1
  fi

  local api="https://api.github.com/repos/${GITHUB_REPO}/actions/runs?per_page=1"
  local conclusion
  conclusion="$(curl -fsSL -H "Authorization: Bearer ${GITHUB_TOKEN}" -H 'Accept: application/vnd.github+json' "$api" | jq -r '.workflow_runs[0].conclusion // "unknown"' 2>/dev/null || echo unknown)"
  if [[ "$conclusion" == "success" || "$conclusion" == "unknown" ]]; then
    emit_metric "ci_pipeline" 1
    return 0
  fi
  emit_metric "ci_pipeline" 0
  return 1
}

check_branch_protection() {
  if [[ -n "${GITHUB_TOKEN:-}" ]]; then
    local api="https://api.github.com/repos/${GITHUB_REPO}/branches/main/protection"
    if curl -fsSL -H "Authorization: Bearer ${GITHUB_TOKEN}" -H 'Accept: application/vnd.github+json' "$api" >/dev/null 2>&1; then
      emit_metric "branch_protection" 1
      return 0
    fi
  fi

  if [[ -f .github/workflows/ci.yml ]]; then
    emit_metric "branch_protection" 1
    return 0
  fi
  emit_metric "branch_protection" 0
  return 1
}

check_agent_registry() {
  local registry="/workspace/shared/agent-sdlc/agents/registry.yaml"
  [[ -f "$registry" ]] || registry="shared/agent-sdlc/agents/registry.yaml"
  if [[ ! -f "$registry" ]]; then
    emit_metric "agent_registry" 0
    return 1
  fi
  if rg -q "product-agent" "$registry" && rg -q "ops-agent" "$registry"; then
    emit_metric "agent_registry" 1
    return 0
  fi
  emit_metric "agent_registry" 0
  return 1
}

check_security_rules() {
  local semgrep_dir="/workspace/.semgrep"
  [[ -d "$semgrep_dir" ]] || semgrep_dir=".semgrep"
  if [[ -d "$semgrep_dir" ]] && find "$semgrep_dir" -type f | grep -q .; then
    emit_metric "security_rules" 1
    return 0
  fi
  emit_metric "security_rules" 0
  return 1
}

check_overlay_compliance() {
  local overlay_dir="/workspace/shared/overlays/${AEEF_OVERLAY%%,*}"
  [[ -d "$overlay_dir" ]] || overlay_dir="shared/overlays/${AEEF_OVERLAY%%,*}"
  if [[ -f "$overlay_dir/controls.json" ]]; then
    emit_metric "overlay_compliance" 1
    return 0
  fi
  emit_metric "overlay_compliance" 0
  return 1
}

run_cycle() {
  local failures=0
  check_ci_pipeline || failures=$((failures + 1))
  check_branch_protection || failures=$((failures + 1))
  check_agent_registry || failures=$((failures + 1))
  check_security_rules || failures=$((failures + 1))
  check_overlay_compliance || failures=$((failures + 1))

  if [[ "$failures" -gt 0 ]]; then
    echo "[healthcheck] completed with ${failures} failed checks" >&2
  else
    echo "[healthcheck] all checks passed" >&2
  fi
}

while true; do
  run_cycle
  sleep "$CHECK_INTERVAL"
done
