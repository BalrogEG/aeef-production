#!/usr/bin/env bash
set -euo pipefail

agent_id="${1:-}"
[[ -n "$agent_id" ]] || { echo "usage: $0 <agent-id>" >&2; exit 1; }

root="${AEEF_ROOT:-$(pwd)}"
registry="$root/shared/agent-sdlc/agents/registry.yaml"
[[ -f "$registry" ]] || registry="shared/agent-sdlc/agents/registry.yaml"
[[ -f "$registry" ]] || { echo "registry not found" >&2; exit 1; }

if command -v python3 >/dev/null 2>&1; then
  python3 - "$registry" "$agent_id" <<'PY'
import sys
from pathlib import Path
p = Path(sys.argv[1])
agent = sys.argv[2]
text = p.read_text()
lines = text.splitlines()
out=[]
in_block=False
match=False
for line in lines:
    if line.startswith('- id: '):
        in_block=True
        match = line.strip() == f'- id: {agent}'
    if match and line.strip().startswith('status: '):
        out.append('  status: suspended')
        match = False
        continue
    out.append(line)
p.write_text('\n'.join(out) + ('\n' if text.endswith('\n') else ''))
PY
else
  sed -i.bak "/- id: ${agent_id}/,/status:/ s/status: .*/  status: suspended/" "$registry"
fi

mkdir -p "$root/incidents"
./$(realpath --relative-to="$root" "$root/shared/scripts/log-incident.sh" 2>/dev/null || echo "shared/scripts/log-incident.sh") P2 agent-violation "Suspended ${agent_id}" || true

echo "agent suspended: $agent_id"
