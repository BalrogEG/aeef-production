#!/usr/bin/env bash
set -euo pipefail

category=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --category) category="${2:-}"; shift 2 ;;
    *) echo "unknown arg: $1" >&2; exit 1 ;;
  esac
done
[[ -n "$category" ]] || { echo "usage: $0 --category <linting|ci|security|all>" >&2; exit 1; }

root="${AEEF_ROOT:-$(pwd)}"
base_dir="$root/.aeef/baselines"
[[ -d "$base_dir" ]] || { echo "missing baselines dir: $base_dir" >&2; exit 1; }

restore_file() {
  local src="$1" dst="$2"
  mkdir -p "$(dirname "$dst")"
  cp "$src" "$dst"
  echo "restored $(basename "$src") -> $dst"
}

case "$category" in
  linting)
    for f in "$base_dir"/*ruff*.json "$base_dir"/*eslint*.json "$base_dir"/*golangci*.json; do [[ -f "$f" ]] && restore_file "$f" "$root/.aeef/restored/$(basename "$f")"; done
    ;;
  ci)
    [[ -f "$base_dir/ci-stages.json" ]] && restore_file "$base_dir/ci-stages.json" "$root/.aeef/restored/ci-stages.json"
    ;;
  security)
    [[ -f "$base_dir/semgrep-rules.json" ]] && restore_file "$base_dir/semgrep-rules.json" "$root/.aeef/restored/semgrep-rules.json"
    ;;
  all)
    for f in "$base_dir"/*.json; do [[ -f "$f" ]] && restore_file "$f" "$root/.aeef/restored/$(basename "$f")"; done
    ;;
  *) echo "invalid category: $category" >&2; exit 1 ;;
esac

if [[ -d "$root/.git" ]]; then
  git -C "$root" add .aeef/restored || true
  git -C "$root" commit -m "chore(aeef): restore ${category} baseline" || true
fi
