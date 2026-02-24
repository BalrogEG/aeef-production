#!/usr/bin/env bash
set -euo pipefail

services="${1:-${AFFECTED_SERVICES:-}}"
compose_file="${COMPOSE_FILE:-docker-compose.yml}"
[[ -n "$services" ]] || { echo "usage: $0 <comma-separated-services>" >&2; exit 1; }

IFS=',' read -r -a svc_arr <<< "$services"
for svc in "${svc_arr[@]}"; do
  svc="$(echo "$svc" | xargs)"
  [[ -n "$svc" ]] || continue
  if command -v docker >/dev/null 2>&1 && [[ -f "$compose_file" ]]; then
    docker compose -f "$compose_file" stop "$svc" || true
  fi
  if command -v iptables >/dev/null 2>&1; then
    iptables -I OUTPUT -m comment --comment "aeef isolate $svc" -j DROP || true
  fi
  echo "isolated service: $svc"
done
