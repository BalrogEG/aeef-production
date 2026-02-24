#!/usr/bin/env bash
set -euo pipefail

root="${AEEF_ROOT:-$(pwd)}"
history_file="${DEPLOYMENT_HISTORY_FILE:-$root/deployments/history.json}"
mode=""
target_commit=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --to-last-known-good)
      mode="lkg"
      shift
      ;;
    --to-commit)
      mode="commit"
      target_commit="${2:-}"
      shift 2
      ;;
    *)
      echo "unknown arg: $1" >&2
      exit 1
      ;;
  esac
done

if [[ -z "$mode" ]]; then
  echo "usage: $0 --to-last-known-good | --to-commit <sha>" >&2
  exit 1
fi

if [[ "$mode" == "lkg" ]]; then
  if [[ ! -f "$history_file" ]]; then
    echo "missing deployment history: $history_file" >&2
    exit 1
  fi
  target_commit="$(jq -r '.deployments | map(select(.status=="healthy")) | last.commit // empty' "$history_file")"
fi

[[ -n "$target_commit" ]] || { echo "could not resolve rollback target" >&2; exit 1; }

prov_ref=""
if [[ -f "$history_file" ]]; then
  prov_ref="$(jq -r --arg c "$target_commit" '.deployments[]?|select(.commit==$c)|.provenanceRef // empty' "$history_file" | tail -1)"
fi
if [[ -n "$prov_ref" && ! -f "$root/$prov_ref" ]]; then
  echo "warning: provenance record not found at $root/$prov_ref" >&2
fi

if [[ -d "$root/.git" ]]; then
  git -C "$root" checkout "$target_commit"
fi

if command -v docker >/dev/null 2>&1 && [[ -f "$root/docker-compose.yml" ]]; then
  (cd "$root" && docker compose up -d --build) || true
fi

health_url="${HEALTHCHECK_URL:-http://localhost:8080/health}"
if command -v curl >/dev/null 2>&1; then
  curl -fsS "$health_url" >/dev/null || echo "warning: health verification failed at $health_url" >&2
fi

mkdir -p "$root/deployments"
[[ -f "$history_file" ]] || echo '{"deployments":[],"rollbacks":[]}' > "$history_file"

tmp="$(mktemp)"
jq --arg c "$target_commit" --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg reason "rollback executed" '.rollbacks += [{commit:$c,timestamp:$ts,reason:$reason,initiator:"manual"}]' "$history_file" > "$tmp"
mv "$tmp" "$history_file"

echo "rolled back to $target_commit"
